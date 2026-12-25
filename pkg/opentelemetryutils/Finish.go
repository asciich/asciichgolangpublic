package opentelemetryutils

import (
	"context"
	"time"

	"go.opentelemetry.io/otel/codes"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// finishTimeout limits the time used to flush the spans at the end of the run.
// A fresh context is used since the context of the run may already be cancelled (e.g. by Ctrl+C).
const finishTimeout = 5 * time.Second

// Finish ends the run started by Start: the root span is ended, the pending spans are flushed
// to the exporter (if any) and the tracer provider is shut down.
//
// If runErr is not nil it is recorded on the root span and the span is marked as failed.
//
// Finish is idempotent. It does nothing and returns nil if no run is started.
// It is safe for concurrent use. The flush is limited to a few seconds.
//
// Finish is also called by logging.LogFatal before the process exits.
func Finish(runErr error) error {
	runMutex.Lock()
	state := currentRun
	currentRun = nil
	runMutex.Unlock()

	if state == nil {
		return nil
	}

	if runErr != nil {
		state.span.RecordError(runErr)
		state.span.SetStatus(codes.Error, runErr.Error())
	}

	state.span.End()

	ctx, cancel := context.WithTimeout(context.Background(), finishTimeout)
	defer cancel()

	err := state.provider.Shutdown(ctx)
	if err != nil {
		return tracederrors.TracedErrorf("Shutdown of the OpenTelemetry tracer provider failed: %w", err)
	}

	return nil
}
