package datetime

import (
	"context"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// WaitOrContextDone waits for the given duration or until the context is cancelled,
// whichever happens first.
//
// A cancelled context is reported as error so callers can distinguish between
// "wait finished" and "wait interrupted". This way callers never end up in a
// half applied state because of an unnoticed cancellation.
func WaitOrContextDone(ctx context.Context, duration time.Duration) error {
	if ctx == nil {
		return tracederrors.TracedErrorNil("ctx")
	}

	if duration <= 0 {
		return tracederrors.TracedErrorf("duration must be greater than 0 but is '%s'", duration)
	}

	logging.LogInfoByCtxf(ctx, "Wait for '%s' started.", duration)

	timer := time.NewTimer(duration)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return tracederrors.TracedErrorf("Wait of '%s' interrupted: %w", duration, ctx.Err())
	case <-timer.C:
	}

	logging.LogInfoByCtxf(ctx, "Wait for '%s' finished.", duration)

	return nil
}
