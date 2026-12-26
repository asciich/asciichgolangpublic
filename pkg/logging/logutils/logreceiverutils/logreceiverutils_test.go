package logreceiverutils_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/loggeneric"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/logreceiverutils"
)

const (
	testLine5424 = `<14>1 2026-12-25T23:20:01+01:00 ds-muehlacker Connection 4321 - - User [admin] logged in via [SSH].`
	testLine3164 = `<13>Dec 25 23:20:02 ds-muehlacker sshd[12]: Accepted password for admin`
)

func getFreeTcpPort(t *testing.T) int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	return listener.Addr().(*net.TCPAddr).Port
}

func getFreeUdpPort(t *testing.T) int {
	packetConn, err := net.ListenPacket("udp", "127.0.0.1:0")
	require.NoError(t, err)
	defer packetConn.Close()

	return packetConn.LocalAddr().(*net.UDPAddr).Port
}

// Reads one json line and returns it as generic map (to check the raw json fields) and as loggeneric.Log.
func readJsonLine(t *testing.T, reader *bufio.Reader) (map[string]any, *loggeneric.Log) {
	line, err := reader.ReadBytes('\n')
	require.NoError(t, err)

	generic := map[string]any{}
	require.NoError(t, json.Unmarshal(line, &generic))

	parsed := &loggeneric.Log{}
	require.NoError(t, json.Unmarshal(line, parsed))

	return generic, parsed
}

func TestParseLog(t *testing.T) {
	t.Run("detects RFC5424", func(t *testing.T) {
		parsed, err := logreceiverutils.ParseLog(testLine5424)
		require.NoError(t, err)
		require.Equal(t, loggeneric.FormatRfc5424, parsed.Format)
		require.Equal(t, "Connection", parsed.AppName)
	})

	t.Run("detects RFC3164", func(t *testing.T) {
		parsed, err := logreceiverutils.ParseLog(testLine3164)
		require.NoError(t, err)
		require.Equal(t, loggeneric.FormatRfc3164, parsed.Format)
		require.Equal(t, "sshd", parsed.AppName)
	})

	t.Run("unknown format keeps the whole line", func(t *testing.T) {
		parsed, err := logreceiverutils.ParseLog("hello world")
		require.NoError(t, err)
		require.Equal(t, loggeneric.FormatUnknown, parsed.Format)
		require.Equal(t, "hello world", parsed.Message)
		require.Equal(t, "hello world", parsed.Raw)
		require.Nil(t, parsed.Facility)
	})

	t.Run("unknown format with priority", func(t *testing.T) {
		parsed, err := logreceiverutils.ParseLog("<14>hello")
		require.NoError(t, err)
		require.Equal(t, loggeneric.FormatUnknown, parsed.Format)
		require.Equal(t, "hello", parsed.Message)
		require.Equal(t, "<14>hello", parsed.Raw)
		require.Equal(t, 1, *parsed.Facility)
		require.Equal(t, 6, *parsed.Severity)
	})

	t.Run("unknown format with out of range priority", func(t *testing.T) {
		parsed, err := logreceiverutils.ParseLog("<999>hello")
		require.NoError(t, err)
		require.Equal(t, loggeneric.FormatUnknown, parsed.Format)
		require.Equal(t, "<999>hello", parsed.Message)
		require.Nil(t, parsed.Facility)
	})

	t.Run("trailing line break is removed", func(t *testing.T) {
		parsed, err := logreceiverutils.ParseLog(testLine5424 + "\r\n")
		require.NoError(t, err)
		require.Equal(t, testLine5424, parsed.Raw)
	})

	t.Run("empty line is an error", func(t *testing.T) {
		_, err := logreceiverutils.ParseLog("\n")
		require.Error(t, err)
	})
}

func TestReceiveTcpAsJsonLinesIoReader(t *testing.T) {
	t.Run("newline delimited", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeTcpPort(t)
		reader, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		require.NoError(t, err)
		defer conn.Close()

		_, err = conn.Write([]byte(testLine5424 + "\n" + testLine3164 + "\n"))
		require.NoError(t, err)

		bufferedReader := bufio.NewReader(reader)

		generic, first := readJsonLine(t, bufferedReader)
		require.Equal(t, true, generic["received_log"])
		require.Equal(t, loggeneric.FormatRfc5424, first.Format)
		require.Equal(t, "tcp", first.Protocol)
		require.Equal(t, "127.0.0.1", first.SourceAddress)
		require.NotNil(t, first.ReceivedAt)
		require.Equal(t, testLine5424, first.Raw)

		generic, second := readJsonLine(t, bufferedReader)
		require.Equal(t, true, generic["received_log"])
		require.Equal(t, loggeneric.FormatRfc3164, second.Format)
		require.Equal(t, testLine3164, second.Raw)
	})

	t.Run("octet counting", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeTcpPort(t)
		reader, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		require.NoError(t, err)
		defer conn.Close()

		frames := fmt.Sprintf("%d %s%d %s", len(testLine5424), testLine5424, len(testLine3164), testLine3164)
		_, err = conn.Write([]byte(frames))
		require.NoError(t, err)

		bufferedReader := bufio.NewReader(reader)

		_, first := readJsonLine(t, bufferedReader)
		require.Equal(t, loggeneric.FormatRfc5424, first.Format)
		require.Equal(t, testLine5424, first.Raw)

		_, second := readJsonLine(t, bufferedReader)
		require.Equal(t, loggeneric.FormatRfc3164, second.Format)
		require.Equal(t, testLine3164, second.Raw)
	})

	t.Run("octet counted frame with a line break inside the message is one log", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeTcpPort(t)
		reader, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		require.NoError(t, err)
		defer conn.Close()

		multiLine := "<14>1 - h a 1 m - first line\nsecond line"
		_, err = conn.Write([]byte(fmt.Sprintf("%d %s", len(multiLine), multiLine)))
		require.NoError(t, err)

		bufferedReader := bufio.NewReader(reader)

		_, parsed := readJsonLine(t, bufferedReader) // The json line itself contains no raw line break.
		require.Equal(t, "first line\nsecond line", parsed.Message)
	})

	t.Run("unknown format is not lost", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeTcpPort(t)
		reader, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
		require.NoError(t, err)
		defer conn.Close()

		_, err = conn.Write([]byte("<14>just some text\n"))
		require.NoError(t, err)

		generic, parsed := readJsonLine(t, bufio.NewReader(reader))
		require.Equal(t, true, generic["received_log"])
		require.Equal(t, loggeneric.FormatUnknown, parsed.Format)
		require.Equal(t, "just some text", parsed.Message)
	})

	t.Run("multiple connections", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeTcpPort(t)
		reader, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		for _, line := range []string{testLine5424, testLine3164} {
			conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
			require.NoError(t, err)
			defer conn.Close()

			_, err = conn.Write([]byte(line + "\n"))
			require.NoError(t, err)
		}

		bufferedReader := bufio.NewReader(reader)
		_, first := readJsonLine(t, bufferedReader)
		_, second := readJsonLine(t, bufferedReader)

		require.ElementsMatch(t, []string{testLine5424, testLine3164}, []string{first.Raw, second.Raw})
	})

	t.Run("reader returns EOF when the context is done", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeTcpPort(t)
		reader, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		cancel()

		_, err = bufio.NewReader(reader).ReadBytes('\n')
		require.ErrorIs(t, err, io.EOF)
	})

	t.Run("port in use is an error", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeTcpPort(t)
		_, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		_, err = logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, port)
		require.Error(t, err)
	})

	t.Run("invalid port", func(t *testing.T) {
		_, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(context.Background(), 0)
		require.Error(t, err)

		_, err = logreceiverutils.ReceiveTcpAsJsonLinesIoReader(context.Background(), 70000)
		require.Error(t, err)
	})
}

func TestReceiveUdpAsJsonLinesIoReader(t *testing.T) {
	t.Run("receives and parses datagrams", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeUdpPort(t)
		reader, err := logreceiverutils.ReceiveUdpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		conn, err := net.Dial("udp", fmt.Sprintf("127.0.0.1:%d", port))
		require.NoError(t, err)
		defer conn.Close()

		_, err = conn.Write([]byte(testLine5424))
		require.NoError(t, err)

		bufferedReader := bufio.NewReader(reader)

		generic, first := readJsonLine(t, bufferedReader)
		require.Equal(t, true, generic["received_log"])
		require.Equal(t, loggeneric.FormatRfc5424, first.Format)
		require.Equal(t, "udp", first.Protocol)
		require.Equal(t, "127.0.0.1", first.SourceAddress)
		require.NotNil(t, first.ReceivedAt)
		require.Equal(t, testLine5424, first.Raw)

		_, err = conn.Write([]byte(testLine3164 + "\n"))
		require.NoError(t, err)

		_, second := readJsonLine(t, bufferedReader)
		require.Equal(t, loggeneric.FormatRfc3164, second.Format)
		require.Equal(t, testLine3164, second.Raw)
	})

	t.Run("reader returns EOF when the context is done", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		port := getFreeUdpPort(t)
		reader, err := logreceiverutils.ReceiveUdpAsJsonLinesIoReader(ctx, port)
		require.NoError(t, err)

		cancel()

		_, err = bufio.NewReader(reader).ReadBytes('\n')
		require.ErrorIs(t, err, io.EOF)
	})

	t.Run("invalid port", func(t *testing.T) {
		_, err := logreceiverutils.ReceiveUdpAsJsonLinesIoReader(context.Background(), 0)
		require.Error(t, err)

		_, err = logreceiverutils.ReceiveUdpAsJsonLinesIoReader(context.Background(), 70000)
		require.Error(t, err)
	})
}

func TestCopyJsonLines(t *testing.T) {
	t.Run("copies the lines of all readers", func(t *testing.T) {
		buffer := new(bytes.Buffer)

		err := logreceiverutils.CopyJsonLines(
			context.Background(),
			buffer,
			strings.NewReader("{\"a\":1}\n{\"a\":2}\n"),
			strings.NewReader("{\"b\":1}\n"),
		)
		require.NoError(t, err)

		lines := strings.Split(strings.TrimSuffix(buffer.String(), "\n"), "\n")
		require.ElementsMatch(t, []string{`{"a":1}`, `{"a":2}`, `{"b":1}`}, lines)
	})

	t.Run("last line without newline gets a newline", func(t *testing.T) {
		buffer := new(bytes.Buffer)

		err := logreceiverutils.CopyJsonLines(context.Background(), buffer, strings.NewReader(`{"a":1}`))
		require.NoError(t, err)
		require.Equal(t, "{\"a\":1}\n", buffer.String())
	})

	t.Run("receiver to writer", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		tcpPort := getFreeTcpPort(t)
		udpPort := getFreeUdpPort(t)

		tcpReader, err := logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, tcpPort)
		require.NoError(t, err)

		udpReader, err := logreceiverutils.ReceiveUdpAsJsonLinesIoReader(ctx, udpPort)
		require.NoError(t, err)

		output, outputWriter := io.Pipe()
		done := make(chan error, 1)
		go func() {
			done <- logreceiverutils.CopyJsonLines(ctx, outputWriter, tcpReader, udpReader)
			_ = outputWriter.Close()
		}()

		tcpConn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", tcpPort))
		require.NoError(t, err)
		defer tcpConn.Close()

		udpConn, err := net.Dial("udp", fmt.Sprintf("127.0.0.1:%d", udpPort))
		require.NoError(t, err)
		defer udpConn.Close()

		_, err = tcpConn.Write([]byte(testLine5424 + "\n"))
		require.NoError(t, err)

		_, err = udpConn.Write([]byte(testLine3164))
		require.NoError(t, err)

		bufferedOutput := bufio.NewReader(output)
		_, first := readJsonLine(t, bufferedOutput)
		_, second := readJsonLine(t, bufferedOutput)

		require.ElementsMatch(t,
			[]string{"tcp", "udp"},
			[]string{first.Protocol, second.Protocol},
		)

		cancel()
		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(10 * time.Second):
			t.Fatal("CopyJsonLines did not return after the context was cancelled")
		}
	})

	t.Run("no readers is an error", func(t *testing.T) {
		err := logreceiverutils.CopyJsonLines(context.Background(), new(bytes.Buffer))
		require.Error(t, err)
	})

	t.Run("nil writer is an error", func(t *testing.T) {
		err := logreceiverutils.CopyJsonLines(context.Background(), nil, strings.NewReader("x\n"))
		require.Error(t, err)
	})
}
