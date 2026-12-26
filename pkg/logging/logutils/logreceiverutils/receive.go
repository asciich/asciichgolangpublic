package logreceiverutils

import (
	"io"
	"net"
	"strings"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	protocolTcp = "tcp"
	protocolUdp = "udp"
)

func checkPort(port int) error {
	if port < 1 || port > 65535 {
		return tracederrors.TracedErrorf("Invalid port '%d'. It must be between 1 and 65535.", port)
	}

	return nil
}

// Returns the host part of an address as reported by the network stack ("192.168.1.10:51234" -> "192.168.1.10").
func getHostOfAddress(address string) string {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return address
	}

	return host
}

// Parses the received message, marks it as received log and writes it as one json line to the pipe.
//
// Empty messages (e.g. a keep alive line break) are ignored.
// A write error means the pipe is closed which happens when the context is done.
func writeReceivedLog(pipeWriter *io.PipeWriter, raw []byte, protocol string, sourceAddress string) error {
	line := strings.TrimRight(string(raw), "\r\n\x00")
	if line == "" {
		return nil // Nothing to write for empty messages.
	}

	parsed, err := ParseLog(line)
	if err != nil {
		return err
	}

	receivedAt := time.Now()
	parsed.ReceivedLog = true
	parsed.ReceivedAt = &receivedAt
	parsed.Protocol = protocol
	parsed.SourceAddress = sourceAddress

	jsonLine, err := parsed.ToJsonLine()
	if err != nil {
		return err
	}

	_, err = pipeWriter.Write(jsonLine)
	if err != nil {
		return tracederrors.TracedErrorf("Write received log to the reader failed: %w", err)
	}

	return nil
}
