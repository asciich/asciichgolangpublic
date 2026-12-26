package loggeneric

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// The detected format of a log line.
const (
	FormatRfc5424 = "rfc5424"
	FormatRfc3164 = "rfc3164"
	FormatUnknown = "unknown"
)

// Log levels as they are understood by Grafana / Loki.
const (
	LevelCritical = "critical"
	LevelError    = "error"
	LevelWarning  = "warning"
	LevelInfo     = "info"
	LevelDebug    = "debug"
)

// Highest valid syslog priority value: facility 23 * 8 + severity 7.
const MaxPriority = 191

var severityNames = []string{"emerg", "alert", "crit", "err", "warning", "notice", "info", "debug"}

// Log is the generic representation of a single log entry.
//
// ReceivedLog is set to true for every log entry which was received by a log receiver.
// This allows to distinguish received logs from other json logs written to the same output.
type Log struct {
	// Always true for received logs.
	ReceivedLog bool `json:"received_log"`

	// Time when the log was received. Not set for logs which were only parsed.
	ReceivedAt *time.Time `json:"received_at,omitempty"`

	// One of FormatRfc5424, FormatRfc3164 or FormatUnknown.
	Format string `json:"format"`

	// Transport protocol the log was received with: "tcp" or "udp".
	Protocol string `json:"proto,omitempty"`

	// Address of the sender as reported by the network stack.
	SourceAddress string `json:"src,omitempty"`

	Facility     *int   `json:"facility,omitempty"`
	Severity     *int   `json:"severity,omitempty"`
	SeverityName string `json:"severity_name,omitempty"`
	Level        string `json:"level,omitempty"`

	// Timestamp as written by the sending device. Kept as string since RFC3164 timestamps have no year and no timezone.
	DeviceTimestamp string `json:"device_ts,omitempty"`

	Hostname string `json:"host,omitempty"`
	AppName  string `json:"app,omitempty"`
	ProcId   string `json:"procid,omitempty"`
	MsgId    string `json:"msgid,omitempty"`

	// RFC5424 structured data: SD-ID -> parameter name -> parameter value.
	StructuredData map[string]map[string]string `json:"sd,omitempty"`

	// The free text part of the log.
	Message string `json:"msg"`

	// The complete log line as it was received.
	Raw string `json:"raw"`
}

// Sets Facility, Severity, SeverityName and Level according to the syslog priority value (facility * 8 + severity).
func (l *Log) SetPriority(priority int) error {
	if l == nil {
		return tracederrors.TracedErrorNil("log")
	}

	if priority < 0 || priority > MaxPriority {
		return tracederrors.TracedErrorf("Invalid syslog priority '%d'. It must be between 0 and '%d'.", priority, MaxPriority)
	}

	facility := priority >> 3
	severity := priority & 7

	l.Facility = &facility
	l.Severity = &severity
	l.SeverityName = severityNames[severity]
	l.Level = levelBySeverity(severity)

	return nil
}

// Returns the log as one single line of json including the trailing newline.
//
// Newlines inside of the log are escaped by the json encoding so the result always is exactly one line.
func (l *Log) ToJsonLine() ([]byte, error) {
	if l == nil {
		return nil, tracederrors.TracedErrorNil("log")
	}

	buffer := new(bytes.Buffer)

	encoder := json.NewEncoder(buffer)
	encoder.SetEscapeHTML(false) // Keep '<' and '>' readable in the raw field.

	err := encoder.Encode(l) // Encode appends the newline.
	if err != nil {
		return nil, tracederrors.TracedErrorf("Encode log as json line failed: %w", err)
	}

	return buffer.Bytes(), nil
}

func levelBySeverity(severity int) string {
	switch severity {
	case 0, 1, 2:
		return LevelCritical
	case 3:
		return LevelError
	case 4:
		return LevelWarning
	case 5, 6:
		return LevelInfo
	default:
		return LevelDebug
	}
}
