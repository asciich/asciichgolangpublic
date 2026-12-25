package logging_test

import (
	"context"
	"regexp"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/opentelemetryutils"
)

var traceIdRegexp = regexp.MustCompile(`^[0-9a-f]{32}$`)
var spanIdRegexp = regexp.MustCompile(`^[0-9a-f]{16}$`)

// startOpenTelemetryRun starts a run without an exporter. The run is finished at the end of the test.
func startOpenTelemetryRun(t *testing.T) (traceId string, spanId string) {
	t.Helper()

	t.Setenv(opentelemetryutils.EnvironmentVariableTracesExporter, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterEndpoint, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterTracesEndpoint, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterProtocol, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterTracesProtocol, "")

	require.NoError(t, opentelemetryutils.Finish(nil))

	ctx, err := opentelemetryutils.Start(context.Background(), "logging-test", "test")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, opentelemetryutils.Finish(nil))
	})

	traceId, spanId, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
	require.True(t, found)

	return traceId, spanId
}

func Test_JsonLogging_TraceId(t *testing.T) {
	t.Run("every level writes the trace and span id of the run", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		traceId, spanId := startOpenTelemetryRun(t)
		ctx := contextutils.ContextVerbose()

		logging.Log("m")
		logging.LogBold("m")
		logging.LogInfo("m")
		logging.LogInfof("m %d", 1)
		logging.LogGood("m")
		logging.LogChanged("m")
		logging.LogWarn("m")
		logging.LogError("m")
		logging.LogInfoWithLinePrefix("m", "p")
		logging.LogInfoByCtx(ctx, "m")
		logging.LogWarnByCtxf(ctx, "m %d", 1)
		logging.LogChangedByCtx(ctx, "m")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 12)

		for _, entry := range entries {
			require.Equal(t, traceId, entry["trace_id"], "entry: %v", entry)
			require.Equal(t, spanId, entry["span_id"], "entry: %v", entry)
		}
	})

	t.Run("trace and span id have the W3C format", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		startOpenTelemetryRun(t)

		logging.LogInfo("m")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)

		traceId, ok := entries[0]["trace_id"].(string)
		require.True(t, ok)
		require.Regexp(t, traceIdRegexp, traceId)

		spanId, ok := entries[0]["span_id"].(string)
		require.True(t, ok)
		require.Regexp(t, spanIdRegexp, spanId)
	})

	t.Run("the other fields are unchanged", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		startOpenTelemetryRun(t)

		logging.LogGood("m")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)
		require.Equal(t, "info", entries[0]["level"])
		require.Equal(t, "m", entries[0]["msg"])
		require.Equal(t, "good", entries[0]["event"])
		require.Contains(t, entries[0], "time")
	})

	t.Run("a new run has a new trace id", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)

		firstTraceId, _ := startOpenTelemetryRun(t)
		logging.LogInfo("first")
		require.NoError(t, opentelemetryutils.Finish(nil))

		secondTraceId, _ := startOpenTelemetryRun(t)
		logging.LogInfo("second")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 2)
		require.Equal(t, firstTraceId, entries[0]["trace_id"])
		require.Equal(t, secondTraceId, entries[1]["trace_id"])
		require.NotEqual(t, firstTraceId, secondTraceId)
	})

	t.Run("without a started run no trace fields are written", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		require.NoError(t, opentelemetryutils.Finish(nil))

		logging.LogInfo("m")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)
		require.NotContains(t, entries[0], "trace_id")
		require.NotContains(t, entries[0], "span_id")
	})

	t.Run("the text logging is not changed", func(t *testing.T) {
		startOpenTelemetryRun(t)
		emitted := captureLog(t)

		logging.LogInfo("text")

		require.Equal(t, []string{"text"}, *emitted)
	})
}
