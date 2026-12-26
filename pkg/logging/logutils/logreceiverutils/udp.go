package logreceiverutils

import (
	"context"
	"fmt"
	"io"
	"net"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const maxUdpPacketSize = 65535

// Listens on the given UDP port and returns a reader providing all received logs as json lines (one json object per line).
//
// Each datagram is one log. It is parsed (RFC5424, RFC3164 or unknown, detected automatically) into a loggeneric.Log
// and contains the field "received_log": true.
//
// The reader blocks until a log is received. If the reader is not read fast enough, the receiver blocks
// and the operating system drops further datagrams (UDP has no delivery guarantee).
// When the context is done the socket is closed and the reader returns io.EOF.
// If the socket fails the reader returns the error.
func ReceiveUdpAsJsonLinesIoReader(ctx context.Context, port int) (io.Reader, error) {
	err := checkPort(port)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Receive logs on UDP port '%d' started.", port)

	listenConfig := net.ListenConfig{}
	packetConn, err := listenConfig.ListenPacket(ctx, protocolUdp, fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, tracederrors.TracedErrorf("Listen on UDP port '%d' failed: %w", port, err)
	}

	pipeReader, pipeWriter := io.Pipe()

	context.AfterFunc(ctx, func() {
		_ = packetConn.Close()
		_ = pipeWriter.Close() // The reader returns io.EOF.
	})

	go receiveUdpPackets(ctx, packetConn, pipeWriter, port)

	return pipeReader, nil
}

func receiveUdpPackets(ctx context.Context, packetConn net.PacketConn, pipeWriter *io.PipeWriter, port int) {
	defer packetConn.Close()

	buffer := make([]byte, maxUdpPacketSize)
	count := 0
	for {
		n, address, err := packetConn.ReadFrom(buffer)
		if err != nil {
			if ctx.Err() != nil {
				logging.LogInfoByCtxf(ctx, "Receive logs on UDP port '%d' finished because the context is done: %s. Received '%d' messages.", port, ctx.Err(), count)
				return
			}

			_ = pipeWriter.CloseWithError(tracederrors.TracedErrorf("Read from UDP port '%d' failed: %w", port, err))
			return
		}

		err = writeReceivedLog(pipeWriter, buffer[:n], protocolUdp, getHostOfAddress(address.String()))
		if err != nil {
			if ctx.Err() == nil {
				logging.LogInfoByCtxf(ctx, "Receive logs on UDP port '%d' finished because of an error: %s", port, err)
			}
			return
		}

		count++
	}
}
