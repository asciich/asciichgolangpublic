package logging

import (
	"context"
	"log/slog"

	"github.com/asciich/asciichgolangpublic/pkg/opentelemetryutils"
)

const (
	jsonTraceIdKey = "trace_id"
	jsonSpanIdKey  = "span_id"
)

// jsonTraceHandler wraps a slog.Handler and adds the OpenTelemetry trace and span ID to every record.
//
// The IDs of the span in the context are used. The plain log functions have no context.
// For them the IDs of the root span of the current run are used, see opentelemetryutils.GetTraceIdAndSpanId.
// If there is no span at all (OpenTelemetry not started) the fields are omitted.
type jsonTraceHandler struct {
	slog.Handler
}

func newJsonTraceHandler(handler slog.Handler) slog.Handler {
	return &jsonTraceHandler{Handler: handler}
}

func (h *jsonTraceHandler) Handle(ctx context.Context, record slog.Record) error {
	traceId, spanId, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
	if found {
		record.AddAttrs(
			slog.String(jsonTraceIdKey, traceId),
			slog.String(jsonSpanIdKey, spanId),
		)
	}

	return h.Handler.Handle(ctx, record)
}

// WithAttrs must keep the wrapper. Otherwise the trace ID is lost for loggers derived by With.
func (h *jsonTraceHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return &jsonTraceHandler{Handler: h.Handler.WithAttrs(attrs)}
}

// WithGroup must keep the wrapper. Otherwise the trace ID is lost for loggers derived by WithGroup.
func (h *jsonTraceHandler) WithGroup(name string) slog.Handler {
	return &jsonTraceHandler{Handler: h.Handler.WithGroup(name)}
}
