# opentelemetryutils package

Provides the OpenTelemetry tracing of a run of a process (e.g. a CLI command).

- The tracing is always enabled. Every run is one trace with one root span.
- The trace ID is written to every JSON log line by the [logging](../logging/README.md) package.
- Spans are exported using OTLP over HTTP if an endpoint is configured by the standard OpenTelemetry environment variables. Without a configured endpoint nothing is exported, but the trace ID is still created and logged.

## Usage

```go
import "github.com/asciich/asciichgolangpublic/pkg/opentelemetryutils"

ctx, err := opentelemetryutils.Start(context.Background(), "my-cli", "my-cli files mkdir")
if err != nil {
    return err
}

// ... do the work using ctx. Child spans use otel.Tracer("my-cli").Start(ctx, "name")

// Ends the root span and flushes the spans.
err = opentelemetryutils.Finish(runErr)
```

## Environment variables

| Variable | Effect |
|---|---|
| `OTEL_EXPORTER_OTLP_ENDPOINT` | If set, the spans are exported to this OTLP/HTTP endpoint. |
| `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT` | Same as above, specific for traces. |
| `OTEL_TRACES_EXPORTER` | `otlp` enables the export (default endpoint), `none` disables it. Other values are an error. |
| `OTEL_EXPORTER_OTLP_PROTOCOL` / `OTEL_EXPORTER_OTLP_TRACES_PROTOCOL` | Only `http/protobuf` is supported. Other values are an error. |
| `OTEL_SERVICE_NAME` | Overrides the service name given to `Start`. |

All further `OTEL_EXPORTER_OTLP_*` variables (headers, timeout, certificates, ...) are handled by the OpenTelemetry exporter itself.

## Specifications

For specifications see [opentelemetryutils.spec.md](opentelemetryutils.spec.md)
