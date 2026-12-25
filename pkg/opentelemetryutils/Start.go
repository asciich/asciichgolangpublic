package opentelemetryutils

import (
	"context"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const instrumentationName = "github.com/asciich/asciichgolangpublic/pkg/opentelemetryutils"

// runState holds everything which belongs to the OpenTelemetry run of the current process.
type runState struct {
	provider    *sdktrace.TracerProvider
	span        trace.Span
	spanContext trace.SpanContext
}

var runMutex sync.RWMutex
var currentRun *runState

// Start enables OpenTelemetry tracing for the current run of the process and starts the root span of the run.
//
// Every run is a new trace: the root span always gets a new trace ID.
// The tracing is always enabled. Spans are always created and sampled (AlwaysSample).
// They are only exported if an exporter is configured by the environment, see Exporter.go and the specification.
//
// The returned context contains the root span. Pass it on to create child spans.
//
// The serviceName is used as the resource attribute 'service.name'. It can be overridden by OTEL_SERVICE_NAME.
// The spanName is the name of the root span (e.g. the command path of the CLI command).
//
// Start is idempotent: if a run is already started, no new run is created and the context
// containing the span of the already started run is returned.
//
// Call Finish at the end of the run to end the root span and to flush the spans.
func Start(ctx context.Context, serviceName string, spanName string) (context.Context, error) {
	if serviceName == "" {
		return nil, tracederrors.TracedErrorEmptyString("serviceName")
	}

	if spanName == "" {
		return nil, tracederrors.TracedErrorEmptyString("spanName")
	}

	if ctx == nil {
		ctx = context.Background()
	}

	runMutex.Lock()
	defer runMutex.Unlock()

	if currentRun != nil {
		return trace.ContextWithSpan(ctx, currentRun.span), nil
	}

	res, err := resource.New(
		ctx,
		resource.WithAttributes(attribute.String("service.name", serviceName)),
		resource.WithFromEnv(),
		resource.WithTelemetrySDK(),
	)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Create the OpenTelemetry resource failed: %w", err)
	}

	exporter, err := newExporterByEnvironment(ctx)
	if err != nil {
		return nil, err
	}

	providerOptions := []sdktrace.TracerProviderOption{
		sdktrace.WithSampler(sdktrace.AlwaysSample()),
		sdktrace.WithResource(res),
	}
	if exporter != nil {
		providerOptions = append(providerOptions, sdktrace.WithBatcher(exporter))
	}

	provider := sdktrace.NewTracerProvider(providerOptions...)

	otel.SetTracerProvider(provider)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	ctx, span := provider.Tracer(instrumentationName).Start(
		ctx,
		spanName,
		trace.WithNewRoot(),
		trace.WithSpanKind(trace.SpanKindInternal),
	)

	currentRun = &runState{
		provider:    provider,
		span:        span,
		spanContext: span.SpanContext(),
	}

	return ctx, nil
}
