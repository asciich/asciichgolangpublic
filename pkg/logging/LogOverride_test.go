package logging_test

import (
	"context"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/changesummary"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/terminalcolors"
)

func Test_OverrideLogGoodf(t *testing.T) {
	t.Run("override receives expanded arguments and replaces the default", func(t *testing.T) {
		emitted := captureLog(t)

		var gotMessage string
		var gotArgs []interface{}
		logging.OverrideLogGoodf(func(logmessage string, args ...interface{}) {
			gotMessage = logmessage
			gotArgs = args
		})
		defer logging.OverrideLogGoodf(nil)

		logging.LogGoodf("a %d %s", 1, "x")

		require.Equal(t, "a %d %s", gotMessage)
		require.Equal(t, []interface{}{1, "x"}, gotArgs)
		require.Empty(t, *emitted)
	})
}

func Test_OverrideLogChangedByCtx(t *testing.T) {
	t.Run("override replaces the default and the indicator is set", func(t *testing.T) {
		emitted := captureLog(t)
		ctx := contextutils.WithChangeIndicator(contextutils.ContextVerbose())

		var gotMessage string
		logging.OverrideLogChangedByCtx(func(ctx context.Context, logmessage string) {
			gotMessage = logmessage
		})
		defer logging.OverrideLogChangedByCtx(nil)

		logging.LogChangedByCtx(ctx, "changed")

		require.Equal(t, "changed", gotMessage)
		require.Empty(t, *emitted)
		require.True(t, contextutils.IsChanged(ctx))
	})
}

func Test_OverrideLogChangedByCtxf(t *testing.T) {
	t.Run("override receives expanded arguments and the indicator is set", func(t *testing.T) {
		emitted := captureLog(t)
		ctx := contextutils.WithChangeIndicator(contextutils.ContextVerbose())

		var gotMessage string
		var gotArgs []interface{}
		logging.OverrideLogChangedByCtxf(func(ctx context.Context, logmessage string, args ...interface{}) {
			gotMessage = logmessage
			gotArgs = args
		})
		defer logging.OverrideLogChangedByCtxf(nil)

		logging.LogChangedByCtxf(ctx, "changed %d", 7)

		require.Equal(t, "changed %d", gotMessage)
		require.Equal(t, []interface{}{7}, gotArgs)
		require.Empty(t, *emitted)
		require.True(t, contextutils.IsChanged(ctx))
	})
}

func Test_OverrideLogWarnByCtx(t *testing.T) {
	t.Run("override replaces the default", func(t *testing.T) {
		emitted := captureLog(t)
		ctx := contextutils.ContextVerbose()

		var gotMessage string
		logging.OverrideLogWarnByCtx(func(ctx context.Context, logmessage string) {
			gotMessage = logmessage
		})
		defer logging.OverrideLogWarnByCtx(nil)

		logging.LogWarnByCtx(ctx, "warn")

		require.Equal(t, "warn", gotMessage)
		require.Empty(t, *emitted)
	})
}

func Test_OverrideLogWarnByCtxf(t *testing.T) {
	t.Run("override receives expanded arguments and replaces the default", func(t *testing.T) {
		emitted := captureLog(t)
		ctx := contextutils.ContextVerbose()

		var gotMessage string
		var gotArgs []interface{}
		logging.OverrideLogWarnByCtxf(func(ctx context.Context, logmessage string, args ...interface{}) {
			gotMessage = logmessage
			gotArgs = args
		})
		defer logging.OverrideLogWarnByCtxf(nil)

		logging.LogWarnByCtxf(ctx, "warn %s", "x")

		require.Equal(t, "warn %s", gotMessage)
		require.Equal(t, []interface{}{"x"}, gotArgs)
		require.Empty(t, *emitted)
	})
}

func Test_OverrideLogErrorByCtxf(t *testing.T) {
	t.Run("override receives expanded arguments and replaces the default", func(t *testing.T) {
		emitted := captureLog(t)
		ctx := contextutils.ContextVerbose()

		var gotArgs []interface{}
		logging.OverrideLogErrorByCtxf(func(ctx context.Context, logmessage string, args ...interface{}) {
			gotArgs = args
		})
		defer logging.OverrideLogErrorByCtxf(nil)

		logging.LogErrorByCtxf(ctx, "error %d %d", 1, 2)

		require.Equal(t, []interface{}{1, 2}, gotArgs)
		require.Empty(t, *emitted)
	})
}

func Test_LogByChangeSummaryf(t *testing.T) {
	t.Run("override receives expanded arguments", func(t *testing.T) {
		var gotMessage string
		var gotArgs []interface{}
		logging.OverrideLogByChangeSummaryf(func(changeSummary *changesummary.ChangeSummary, message string, args ...interface{}) {
			gotMessage = message
			gotArgs = args
		})
		defer logging.OverrideLogByChangeSummaryf(nil)

		logging.LogByChangeSummaryf(nil, "count: %d", 2)

		require.Equal(t, "count: %d", gotMessage)
		require.Equal(t, []interface{}{2}, gotArgs)
	})

	t.Run("nil change summary is logged as info", func(t *testing.T) {
		emitted := captureLog(t)

		logging.LogByChangeSummaryf(nil, "count: %d", 2)

		require.Equal(t, []string{"count: 2"}, *emitted)
	})
}

func Test_LogByChangeSummary(t *testing.T) {
	t.Run("unchanged change summary is logged as info", func(t *testing.T) {
		emitted := captureLog(t)

		changeSummary := changesummary.NewChangeSummary()
		logging.LogByChangeSummary(changeSummary, "nothing changed")

		require.Equal(t, []string{"nothing changed"}, *emitted)
	})

	t.Run("changed change summary is logged as changed", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Color is not implemented on Windows.")
		}

		emitted := captureLog(t)

		changeSummary := changesummary.NewChangeSummary()
		changeSummary.IncrementNumberOfChanges()
		logging.LogByChangeSummary(changeSummary, "a change was performed")

		require.Equal(
			t,
			[]string{terminalcolors.CODE_MANGENTA + "a change was performed" + terminalcolors.CODE_NO_COLOR},
			*emitted,
		)
	})
}
