package logging

import (
	"context"
	"io"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// The fatal level is not part of log/slog. It is defined above the error level.
const jsonLevelFatal = slog.Level(12)

const (
	jsonEventKey     = "event"
	jsonEventGood    = "good"
	jsonEventChanged = "changed"
	jsonPrefixKey    = "prefix"
)

var jsonLogMutex sync.RWMutex
var jsonLogger *slog.Logger

// EnableJsonLogging switches all default logging to JSON lines written to stderr.
//
// See the JSON logging section of logging.spec.md for the format.
// If OpenTelemetry is started (see the opentelemetryutils package) every line contains the trace_id and span_id.
// The function is idempotent and safe for concurrent use. It does not log anything itself.
func EnableJsonLogging() {
	enableJsonLogging(os.Stderr)
}

// EnableJsonLoggingToWriter switches all default logging to JSON lines written to the given writer.
//
// This is mainly useful for tests and for applications which embed the library.
// The function is idempotent and safe for concurrent use. It does not log anything itself.
func EnableJsonLoggingToWriter(writer io.Writer) error {
	if writer == nil {
		return tracederrors.TracedErrorNil("writer")
	}

	enableJsonLogging(writer)

	return nil
}

// DisableJsonLogging switches back to the default human readable text logging.
//
// The function is idempotent and safe for concurrent use. It does not log anything itself.
func DisableJsonLogging() {
	jsonLogMutex.Lock()
	defer jsonLogMutex.Unlock()

	jsonLogger = nil
}

// IsJsonLoggingEnabled returns true if the default logging is switched to JSON.
func IsJsonLoggingEnabled() bool {
	jsonLogMutex.RLock()
	defer jsonLogMutex.RUnlock()

	return jsonLogger != nil
}

func enableJsonLogging(writer io.Writer) {
	handler := slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level:       slog.LevelInfo,
		ReplaceAttr: jsonReplaceAttr,
	})

	jsonLogMutex.Lock()
	defer jsonLogMutex.Unlock()

	// The trace handler adds the OpenTelemetry trace_id and span_id to every line.
	jsonLogger = slog.New(newJsonTraceHandler(handler))
}

// logJsonIfEnabled writes the message as JSON line if the JSON logging is enabled.
//
// Returns true if the message was written. In this case the caller must not emit the message again.
func logJsonIfEnabled(level slog.Level, message string, attrs ...slog.Attr) bool {
	jsonLogMutex.RLock()
	logger := jsonLogger
	jsonLogMutex.RUnlock()

	if logger == nil {
		return false
	}

	logger.LogAttrs(context.Background(), level, message, attrs...)

	return true
}

func jsonLevelName(level slog.Level) string {
	switch {
	case level >= jsonLevelFatal:
		return "fatal"
	case level >= slog.LevelError:
		return "error"
	case level >= slog.LevelWarn:
		return "warn"
	case level >= slog.LevelInfo:
		return "info"
	default:
		return "debug"
	}
}

// jsonReplaceAttr renames the built in attributes to the format specified in logging.spec.md:
// time in UTC (RFC 3339 with nanoseconds) and the lowercase level name.
func jsonReplaceAttr(groups []string, attr slog.Attr) slog.Attr {
	if len(groups) > 0 {
		return attr
	}

	switch attr.Key {
	case slog.TimeKey:
		if attr.Value.Kind() == slog.KindTime {
			attr.Value = slog.StringValue(attr.Value.Time().UTC().Format(time.RFC3339Nano))
		}
	case slog.LevelKey:
		level, ok := attr.Value.Any().(slog.Level)
		if ok {
			attr.Value = slog.StringValue(jsonLevelName(level))
		}
	}

	return attr
}
