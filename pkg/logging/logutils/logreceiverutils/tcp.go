package logreceiverutils

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	tcpReadBufferSize        = 64 * 1024
	maxOctetCountedFrameSize = 1 << 20
	maxOctetCountDigits      = 7
)

// Listens on the given TCP port and returns a reader providing all received logs as json lines (one json object per line).
//
// Each received log is parsed (RFC5424, RFC3164 or unknown, detected automatically) into a loggeneric.Log
// and contains the field "received_log": true.
//
// Both syslog TCP framings are supported and detected per frame:
//   - Octet counting: "<length> <message>"
//   - Newline delimited: "<message>\n"
//
// Multiple connections are handled concurrently. Every log is written as a whole line, lines are never mixed.
//
// The reader blocks until a log is received. If the reader is not read, the receiver blocks as well (back pressure).
// When the context is done the listener and all connections are closed and the reader returns io.EOF.
// If the listener fails the reader returns the error.
func ReceiveTcpAsJsonLinesIoReader(ctx context.Context, port int) (io.Reader, error) {
	err := checkPort(port)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Receive logs on TCP port '%d' started.", port)

	listenConfig := net.ListenConfig{}
	listener, err := listenConfig.Listen(ctx, protocolTcp, fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, tracederrors.TracedErrorf("Listen on TCP port '%d' failed: %w", port, err)
	}

	pipeReader, pipeWriter := io.Pipe()

	context.AfterFunc(ctx, func() {
		_ = listener.Close()
		_ = pipeWriter.Close() // The reader returns io.EOF.
	})

	go acceptTcpConnections(ctx, listener, pipeWriter, port)

	return pipeReader, nil
}

func acceptTcpConnections(ctx context.Context, listener net.Listener, pipeWriter *io.PipeWriter, port int) {
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() != nil {
				logging.LogInfoByCtxf(ctx, "Receive logs on TCP port '%d' finished because the context is done: %s", port, ctx.Err())
				return
			}

			_ = pipeWriter.CloseWithError(tracederrors.TracedErrorf("Accept on TCP port '%d' failed: %w", port, err))
			return
		}

		go handleTcpConnection(ctx, conn, pipeWriter)
	}
}

func handleTcpConnection(ctx context.Context, conn net.Conn, pipeWriter *io.PipeWriter) {
	defer conn.Close()

	stop := context.AfterFunc(ctx, func() {
		_ = conn.Close()
	})
	defer stop()

	source := getHostOfAddress(conn.RemoteAddr().String())
	logging.LogInfoByCtxf(ctx, "TCP log connection from '%s' accepted.", source)

	reader := bufio.NewReaderSize(conn, tcpReadBufferSize)
	count := 0
	for {
		frame, err := readTcpFrame(reader)
		if err != nil {
			if !errors.Is(err, io.EOF) && ctx.Err() == nil {
				logging.LogInfoByCtxf(ctx, "TCP log connection from '%s' closed because of an error: %s", source, err)
			}
			break
		}

		err = writeReceivedLog(pipeWriter, frame, protocolTcp, source)
		if err != nil {
			if ctx.Err() == nil {
				logging.LogInfoByCtxf(ctx, "TCP log connection from '%s' closed because of an error: %s", source, err)
			}
			break
		}

		count++
	}

	logging.LogInfoByCtxf(ctx, "TCP log connection from '%s' finished. Received '%d' messages.", source, count)
}

// Reads one frame. Octet counted frames start with a digit, newline delimited frames start with '<'.
func readTcpFrame(reader *bufio.Reader) ([]byte, error) {
	first, err := reader.Peek(1)
	if err != nil {
		return nil, err
	}

	if first[0] >= '0' && first[0] <= '9' {
		return readOctetCountedFrame(reader)
	}

	return readNewlineDelimitedFrame(reader)
}

func readOctetCountedFrame(reader *bufio.Reader) ([]byte, error) {
	length := 0
	for digits := 0; ; digits++ {
		character, err := reader.ReadByte()
		if err != nil {
			return nil, tracederrors.TracedErrorf("Read octet count of TCP syslog frame failed: %w", err)
		}

		if character == ' ' {
			break
		}

		if character < '0' || character > '9' || digits >= maxOctetCountDigits {
			return nil, tracederrors.TracedErrorf("Invalid octet count in TCP syslog frame.")
		}

		length = length*10 + int(character-'0')
	}

	if length == 0 || length > maxOctetCountedFrameSize {
		return nil, tracederrors.TracedErrorf("Invalid octet count '%d' in TCP syslog frame. It must be between 1 and '%d'.", length, maxOctetCountedFrameSize)
	}

	frame := make([]byte, length)
	_, err := io.ReadFull(reader, frame)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Read octet counted TCP syslog frame of '%d' bytes failed: %w", length, err)
	}

	return frame, nil
}

// Lines longer than the read buffer are split into multiple frames.
func readNewlineDelimitedFrame(reader *bufio.Reader) ([]byte, error) {
	line, err := reader.ReadSlice('\n')
	if err != nil && !errors.Is(err, bufio.ErrBufferFull) {
		if errors.Is(err, io.EOF) {
			if len(line) > 0 {
				return append([]byte(nil), line...), nil // Last line without trailing newline.
			}

			return nil, io.EOF
		}

		return nil, tracederrors.TracedErrorf("Read newline delimited TCP syslog frame failed: %w", err)
	}

	return append([]byte(nil), line...), nil
}
