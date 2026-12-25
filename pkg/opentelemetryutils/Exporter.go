package opentelemetryutils

import (
	"context"
	"errors"
	"os"
	"strings"

	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// EnvironmentVariableTracesExporter selects the exporter. Supported values: "otlp", "none" or unset.
	EnvironmentVariableTracesExporter = "OTEL_TRACES_EXPORTER"

	// EnvironmentVariableExporterEndpoint is the standard OpenTelemetry endpoint. If set, the OTLP exporter is used.
	EnvironmentVariableExporterEndpoint = "OTEL_EXPORTER_OTLP_ENDPOINT"

	// EnvironmentVariableExporterTracesEndpoint is the traces specific endpoint. If set, the OTLP exporter is used.
	EnvironmentVariableExporterTracesEndpoint = "OTEL_EXPORTER_OTLP_TRACES_ENDPOINT"

	// EnvironmentVariableExporterProtocol is the standard OpenTelemetry protocol. Only "http/protobuf" is supported.
	EnvironmentVariableExporterProtocol = "OTEL_EXPORTER_OTLP_PROTOCOL"

	// EnvironmentVariableExporterTracesProtocol is the traces specific protocol. Only "http/protobuf" is supported.
	EnvironmentVariableExporterTracesProtocol = "OTEL_EXPORTER_OTLP_TRACES_PROTOCOL"
)

const (
	exporterOtlp         = "otlp"
	exporterNone         = "none"
	protocolHttpProtobuf = "http/protobuf"
)

// ErrUnsupportedExporter is returned (wrapped) if OTEL_TRACES_EXPORTER has an unsupported value.
// Use errors.Is to check for it.
var ErrUnsupportedExporter = errors.New("unsupported OpenTelemetry traces exporter")

// ErrUnsupportedProtocol is returned (wrapped) if the OTLP protocol is not "http/protobuf".
// Use errors.Is to check for it.
var ErrUnsupportedProtocol = errors.New("unsupported OpenTelemetry OTLP protocol")

// newExporterByEnvironment creates the span exporter requested by the environment.
//
// A nil exporter together with a nil error is a valid result and means "do not export".
// This is the case if no endpoint is configured or if OTEL_TRACES_EXPORTER=none.
// The spans are still created in this case and the trace ID is still available for the logs.
//
// The environment is read with os.Getenv since the environmentvariables package logs using the logging package
// which depends on this package.
func newExporterByEnvironment(ctx context.Context) (sdktrace.SpanExporter, error) {
	exporterName := strings.ToLower(strings.TrimSpace(os.Getenv(EnvironmentVariableTracesExporter)))

	enabled := false
	switch exporterName {
	case exporterNone:
		return nil, nil
	case exporterOtlp:
		enabled = true
	case "":
		enabled = strings.TrimSpace(os.Getenv(EnvironmentVariableExporterEndpoint)) != "" ||
			strings.TrimSpace(os.Getenv(EnvironmentVariableExporterTracesEndpoint)) != ""
	default:
		return nil, tracederrors.TracedErrorf(
			"The environment variable '%s' has the unsupported value '%s'. Supported values are '%s' and '%s': %w",
			EnvironmentVariableTracesExporter,
			exporterName,
			exporterOtlp,
			exporterNone,
			ErrUnsupportedExporter,
		)
	}

	if !enabled {
		return nil, nil
	}

	protocol := strings.TrimSpace(os.Getenv(EnvironmentVariableExporterTracesProtocol))
	if protocol == "" {
		protocol = strings.TrimSpace(os.Getenv(EnvironmentVariableExporterProtocol))
	}

	if protocol != "" && protocol != protocolHttpProtobuf {
		return nil, tracederrors.TracedErrorf(
			"The OTLP protocol '%s' is not supported. Only '%s' is supported: %w",
			protocol,
			protocolHttpProtobuf,
			ErrUnsupportedProtocol,
		)
	}

	// The exporter reads endpoint, headers, timeout, TLS settings, ... from the standard OTEL_EXPORTER_OTLP_* variables.
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Create the OTLP HTTP trace exporter failed: %w", err)
	}

	return exporter, nil
}
