package logging_test

import (
	"context"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
)

// A message containing an escaped percent sign. Without arguments it must be logged unchanged.
const messageWithPercent = "100%% done"

// captureLog replaces the final output of the logging package and returns a pointer to the emitted messages.
// The override is removed automatically at the end of the test.
func captureLog(t *testing.T) *[]string {
	t.Helper()

	emitted := []string{}
	logging.OverrideLog(func(logmessage string) {
		emitted = append(emitted, logmessage)
	})
	t.Cleanup(func() {
		logging.OverrideLog(nil)
	})

	return &emitted
}

func Test_LogByCtx(t *testing.T) {
	t.Run("verbose context emits and records the message", func(t *testing.T) {
		emitted := captureLog(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())

		logging.LogByCtx(ctx, "hello")

		require.Equal(t, []string{"hello"}, *emitted)
		require.Equal(t, "hello\n", logRecorder.String())
	})

	t.Run("silent context neither emits nor records", func(t *testing.T) {
		emitted := captureLog(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextSilent())

		logging.LogByCtx(ctx, "hello")

		require.Empty(t, *emitted)
		require.Equal(t, "", logRecorder.String())
	})
}

func Test_LogWarnByCtx(t *testing.T) {
	t.Run("verbose context emits and records the message", func(t *testing.T) {
		emitted := captureLog(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())

		logging.LogWarnByCtx(ctx, "careful")

		require.Len(t, *emitted, 1)
		require.Contains(t, (*emitted)[0], "careful")
		require.Equal(t, "careful\n", logRecorder.String())
	})

	t.Run("silent context neither emits nor records", func(t *testing.T) {
		emitted := captureLog(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextSilent())

		logging.LogWarnByCtx(ctx, "careful")

		require.Empty(t, *emitted)
		require.Equal(t, "", logRecorder.String())
	})
}

func Test_ByCtxfWithoutArgumentsDoesNotInterpretFormat(t *testing.T) {
	tests := map[string]func(ctx context.Context){
		"LogInfoByCtxf": func(ctx context.Context) {
			logging.LogInfoByCtxf(ctx, messageWithPercent)
		},
		"LogWarnByCtxf": func(ctx context.Context) {
			logging.LogWarnByCtxf(ctx, messageWithPercent)
		},
		"LogErrorByCtxf": func(ctx context.Context) {
			logging.LogErrorByCtxf(ctx, messageWithPercent)
		},
		"LogGoodByCtxf": func(ctx context.Context) {
			logging.LogGoodByCtxf(ctx, messageWithPercent)
		},
		"LogChangedByCtxf": func(ctx context.Context) {
			logging.LogChangedByCtxf(ctx, messageWithPercent)
		},
	}

	for name, logFunc := range tests {
		t.Run(name, func(t *testing.T) {
			emitted := captureLog(t)
			ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())

			logFunc(ctx)

			require.Equal(t, messageWithPercent+"\n", logRecorder.String())
			require.Len(t, *emitted, 1)
			require.Contains(t, (*emitted)[0], messageWithPercent)
		})
	}
}

func Test_ByCtxfWithArgumentsFormats(t *testing.T) {
	t.Run("formatted message is emitted and recorded", func(t *testing.T) {
		emitted := captureLog(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())

		logging.LogWarnByCtxf(ctx, "value: %d", 42)

		require.Len(t, *emitted, 1)
		require.Contains(t, (*emitted)[0], "value: 42")
		require.Equal(t, "value: 42\n", logRecorder.String())
	})
}

func Test_SilentContextRecordsNothing(t *testing.T) {
	t.Run("no level records in a silent context", func(t *testing.T) {
		emitted := captureLog(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextSilent())

		logging.LogInfoByCtx(ctx, "a")
		logging.LogInfoByCtxf(ctx, "a %d", 1)
		logging.LogWarnByCtx(ctx, "a")
		logging.LogWarnByCtxf(ctx, "a %d", 1)
		logging.LogErrorByCtx(ctx, "a")
		logging.LogErrorByCtxf(ctx, "a %d", 1)
		logging.LogGoodByCtx(ctx, "a")
		logging.LogGoodByCtxf(ctx, "a %d", 1)
		logging.LogChangedByCtx(ctx, "a")
		logging.LogChangedByCtxf(ctx, "a %d", 1)

		require.Empty(t, *emitted)
		require.Equal(t, "", logRecorder.String())
	})
}

func Test_RecorderContainsNoColorCodes(t *testing.T) {
	t.Run("recorded messages are plain", func(t *testing.T) {
		logging.LogTurnOnColorOutput()
		defer logging.LogTurnOnColorOutput()
		captureLog(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())

		logging.LogErrorByCtx(ctx, "error")
		logging.LogWarnByCtx(ctx, "warn")
		logging.LogChangedByCtx(ctx, "changed")
		logging.LogGoodByCtx(ctx, "good")

		require.Equal(t, "error\nwarn\nchanged\ngood\n", logRecorder.String())
	})
}

func Test_NestedRecorders(t *testing.T) {
	t.Run("only the innermost recorder records", func(t *testing.T) {
		captureLog(t)
		outerCtx, outerRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())
		innerCtx, innerRecorder := logging.WithLogRecorder(outerCtx)

		logging.LogInfoByCtx(innerCtx, "inner")

		require.Equal(t, "inner\n", innerRecorder.String())
		require.Equal(t, "", outerRecorder.String())
	})
}

func Test_ConcurrentLoggingIntoOneRecorder(t *testing.T) {
	t.Run("all messages are recorded", func(t *testing.T) {
		logging.OverrideLog(func(string) {})
		defer logging.OverrideLog(nil)

		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())

		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				logging.LogInfoByCtx(ctx, "x")
			}()
		}
		wg.Wait()

		require.Equal(t, 20, strings.Count(logRecorder.String(), "x\n"))
	})
}

func Test_ChangeIndicator(t *testing.T) {
	t.Run("info warn error and good do not set the indicator", func(t *testing.T) {
		captureLog(t)
		ctx := contextutils.WithChangeIndicator(contextutils.ContextVerbose())

		logging.LogInfoByCtx(ctx, "a")
		logging.LogWarnByCtx(ctx, "a")
		logging.LogErrorByCtx(ctx, "a")
		logging.LogGoodByCtx(ctx, "a")

		require.False(t, contextutils.IsChanged(ctx))
	})

	t.Run("changed sets the indicator in a silent context", func(t *testing.T) {
		emitted := captureLog(t)
		ctx := contextutils.WithChangeIndicator(contextutils.ContextSilent())

		logging.LogChangedByCtx(ctx, "a")

		require.True(t, contextutils.IsChanged(ctx))
		require.Empty(t, *emitted)
	})

	t.Run("changed formatted sets the indicator in a silent context", func(t *testing.T) {
		emitted := captureLog(t)
		ctx := contextutils.WithChangeIndicator(contextutils.ContextSilent())

		logging.LogChangedByCtxf(ctx, "a %d", 1)

		require.True(t, contextutils.IsChanged(ctx))
		require.Empty(t, *emitted)
	})
}
