package opentelemetryutils

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

// getRunSpanContext returns the span context of the root span of the current run.
// The returned span context is invalid if no run is started.
func getRunSpanContext() trace.SpanContext {
	runMutex.RLock()
	defer runMutex.RUnlock()

	if currentRun == nil {
		return trace.SpanContext{}
	}

	return currentRun.spanContext
}

// getSpanContext returns the span context of the span in the context.
// If the context contains no valid span the span context of the root span of the current run is returned.
func getSpanContext(ctx context.Context) trace.SpanContext {
	if ctx != nil {
		spanContext := trace.SpanContextFromContext(ctx)
		if spanContext.IsValid() {
			return spanContext
		}
	}

	return getRunSpanContext()
}

// GetTraceIdAndSpanId returns the trace ID and the span ID to be used in logs.
//
// The IDs of the span in the context are used. If the context contains no valid span (or is nil)
// the IDs of the root span of the current run are used.
//
// The trace ID is 32 and the span ID 16 lowercase hexadecimal characters (W3C Trace Context format, no hyphens).
// found is false if there is neither a span in the context nor a started run. In this case the IDs are empty.
func GetTraceIdAndSpanId(ctx context.Context) (traceId string, spanId string, found bool) {
	spanContext := getSpanContext(ctx)
	if !spanContext.IsValid() {
		return "", "", false
	}

	return spanContext.TraceID().String(), spanContext.SpanID().String(), true
}
