package opentelemetryutils_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"

	"github.com/asciich/asciichgolangpublic/pkg/opentelemetryutils"
)

var traceIdRegexp = regexp.MustCompile(`^[0-9a-f]{32}$`)
var spanIdRegexp = regexp.MustCompile(`^[0-9a-f]{16}$`)

// clearEnvironment makes sure no exporter is configured by the environment of the test machine.
// The original values are restored at the end of the test.
func clearEnvironment(t *testing.T) {
	t.Helper()

	t.Setenv(opentelemetryutils.EnvironmentVariableTracesExporter, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterEndpoint, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterTracesEndpoint, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterProtocol, "")
	t.Setenv(opentelemetryutils.EnvironmentVariableExporterTracesProtocol, "")
}

// startRun starts a run without an exporter and finishes it at the end of the test.
func startRun(t *testing.T) context.Context {
	t.Helper()

	clearEnvironment(t)
	require.NoError(t, opentelemetryutils.Finish(nil))

	ctx, err := opentelemetryutils.Start(context.Background(), "test-service", "test-span")
	require.NoError(t, err)
	t.Cleanup(func() {
		require.NoError(t, opentelemetryutils.Finish(nil))
	})

	return ctx
}

func Test_Start(t *testing.T) {
	t.Run("empty service name returns an error", func(t *testing.T) {
		clearEnvironment(t)
		require.NoError(t, opentelemetryutils.Finish(nil))

		_, err := opentelemetryutils.Start(context.Background(), "", "span")

		require.Error(t, err)
		_, _, found := opentelemetryutils.GetTraceIdAndSpanId(context.Background())
		require.False(t, found)
	})

	t.Run("empty span name returns an error", func(t *testing.T) {
		clearEnvironment(t)
		require.NoError(t, opentelemetryutils.Finish(nil))

		_, err := opentelemetryutils.Start(context.Background(), "service", "")

		require.Error(t, err)
		_, _, found := opentelemetryutils.GetTraceIdAndSpanId(context.Background())
		require.False(t, found)
	})

	t.Run("trace and span id are valid without an exporter", func(t *testing.T) {
		ctx := startRun(t)

		traceId, spanId, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)

		require.True(t, found)
		require.Regexp(t, traceIdRegexp, traceId)
		require.Regexp(t, spanIdRegexp, spanId)
	})

	t.Run("a nil context is accepted", func(t *testing.T) {
		clearEnvironment(t)
		require.NoError(t, opentelemetryutils.Finish(nil))
		t.Cleanup(func() {
			require.NoError(t, opentelemetryutils.Finish(nil))
		})

		//nolint:staticcheck // A nil context is deliberately tested.
		ctx, err := opentelemetryutils.Start(nil, "service", "span")

		require.NoError(t, err)
		_, _, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
		require.True(t, found)
	})

	t.Run("start is idempotent and keeps the trace id", func(t *testing.T) {
		ctx := startRun(t)
		traceId, spanId, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
		require.True(t, found)

		secondCtx, err := opentelemetryutils.Start(context.Background(), "other-service", "other-span")
		require.NoError(t, err)

		secondTraceId, secondSpanId, found := opentelemetryutils.GetTraceIdAndSpanId(secondCtx)
		require.True(t, found)
		require.Equal(t, traceId, secondTraceId)
		require.Equal(t, spanId, secondSpanId)
	})

	t.Run("every run has its own trace id", func(t *testing.T) {
		ctx := startRun(t)
		firstTraceId, _, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
		require.True(t, found)

		require.NoError(t, opentelemetryutils.Finish(nil))

		ctx = startRun(t)
		secondTraceId, _, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
		require.True(t, found)

		require.NotEqual(t, firstTraceId, secondTraceId)
	})
}

func Test_Finish(t *testing.T) {
	t.Run("without a started run it does nothing", func(t *testing.T) {
		require.NoError(t, opentelemetryutils.Finish(nil))
		require.NoError(t, opentelemetryutils.Finish(nil))
	})

	t.Run("finish removes the run and is idempotent", func(t *testing.T) {
		startRun(t)

		require.NoError(t, opentelemetryutils.Finish(nil))
		_, _, found := opentelemetryutils.GetTraceIdAndSpanId(context.Background())
		require.False(t, found)

		require.NoError(t, opentelemetryutils.Finish(nil))
	})

	t.Run("a run error is recorded and does not make finish fail", func(t *testing.T) {
		startRun(t)

		require.NoError(t, opentelemetryutils.Finish(context.DeadlineExceeded))
	})
}

func Test_GetTraceIdAndSpanId(t *testing.T) {
	t.Run("without a run nothing is found", func(t *testing.T) {
		require.NoError(t, opentelemetryutils.Finish(nil))

		traceId, spanId, found := opentelemetryutils.GetTraceIdAndSpanId(context.Background())

		require.False(t, found)
		require.Equal(t, "", traceId)
		require.Equal(t, "", spanId)
	})

	t.Run("a context without span falls back to the run", func(t *testing.T) {
		ctx := startRun(t)
		runTraceId, runSpanId, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
		require.True(t, found)

		traceId, spanId, found := opentelemetryutils.GetTraceIdAndSpanId(context.Background())

		require.True(t, found)
		require.Equal(t, runTraceId, traceId)
		require.Equal(t, runSpanId, spanId)
	})

	t.Run("a child span keeps the trace id and has its own span id", func(t *testing.T) {
		ctx := startRun(t)
		runTraceId, runSpanId, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
		require.True(t, found)

		childCtx, child := otel.Tracer("test").Start(ctx, "child")
		defer child.End()

		traceId, spanId, found := opentelemetryutils.GetTraceIdAndSpanId(childCtx)

		require.True(t, found)
		require.Equal(t, runTraceId, traceId)
		require.NotEqual(t, runSpanId, spanId)
		require.Regexp(t, spanIdRegexp, spanId)
	})
}

func Test_Exporter(t *testing.T) {
	t.Run("spans are exported to the configured OTLP endpoint", func(t *testing.T) {
		clearEnvironment(t)
		require.NoError(t, opentelemetryutils.Finish(nil))

		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/v1/traces" {
				requests.Add(1)
			}
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		t.Setenv(opentelemetryutils.EnvironmentVariableExporterEndpoint, server.URL)

		_, err := opentelemetryutils.Start(context.Background(), "test-service", "test-span")
		require.NoError(t, err)

		require.NoError(t, opentelemetryutils.Finish(nil))
		require.GreaterOrEqual(t, requests.Load(), int32(1))
	})

	t.Run("none disables the export even if an endpoint is configured", func(t *testing.T) {
		clearEnvironment(t)
		require.NoError(t, opentelemetryutils.Finish(nil))

		var requests atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requests.Add(1)
			w.WriteHeader(http.StatusOK)
		}))
		defer server.Close()

		t.Setenv(opentelemetryutils.EnvironmentVariableExporterEndpoint, server.URL)
		t.Setenv(opentelemetryutils.EnvironmentVariableTracesExporter, "none")

		ctx, err := opentelemetryutils.Start(context.Background(), "test-service", "test-span")
		require.NoError(t, err)
		_, _, found := opentelemetryutils.GetTraceIdAndSpanId(ctx)
		require.True(t, found, "the trace id is available even if nothing is exported")

		require.NoError(t, opentelemetryutils.Finish(nil))
		require.Equal(t, int32(0), requests.Load())
	})

	t.Run("unsupported protocol returns an error and starts no run", func(t *testing.T) {
		clearEnvironment(t)
		require.NoError(t, opentelemetryutils.Finish(nil))
		t.Setenv(opentelemetryutils.EnvironmentVariableExporterEndpoint, "http://localhost:4317")
		t.Setenv(opentelemetryutils.EnvironmentVariableExporterProtocol, "grpc")

		_, err := opentelemetryutils.Start(context.Background(), "test-service", "test-span")

		require.Error(t, err)
		require.ErrorIs(t, err, opentelemetryutils.ErrUnsupportedProtocol)
		_, _, found := opentelemetryutils.GetTraceIdAndSpanId(context.Background())
		require.False(t, found)
	})

	t.Run("unsupported exporter returns an error and starts no run", func(t *testing.T) {
		clearEnvironment(t)
		require.NoError(t, opentelemetryutils.Finish(nil))
		t.Setenv(opentelemetryutils.EnvironmentVariableTracesExporter, "jaeger")

		_, err := opentelemetryutils.Start(context.Background(), "test-service", "test-span")

		require.Error(t, err)
		require.ErrorIs(t, err, opentelemetryutils.ErrUnsupportedExporter)
		require.Contains(t, err.Error(), "jaeger")
		_, _, found := opentelemetryutils.GetTraceIdAndSpanId(context.Background())
		require.False(t, found)
	})
}
