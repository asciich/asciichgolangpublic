# opentelemetryutils specifications

These are the specifications for the [`opentelemetryutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Overview

- The `opentelemetryutils` package contains all OpenTelemetry specific code of this repository. Other packages must not import the OpenTelemetry SDK or exporters directly, they use this package.
- The tracing is **always enabled** on every run of the CLI. There is no flag or environment variable to disable the tracing itself. Only the export can be disabled, see [Exporter](#exporter).
- One run of the process is **one trace**. The root span of the run always gets a new trace ID.
- The package does not use the [logging](../logging/README.md) package, since the `logging` package imports this package to write the trace ID into the JSON logs. This would be an import cycle. For the same reason the environment is read with `os.Getenv` and not with the [environmentvariables](../environmentvariables/README.md) package.
- The package does not need `native...` / `commandexecutor...` dual implementations (see [Package Organization](/AGENTS.md#package-organization-native-and-commandexecutor-implementations)) since it does not interact with files or remote hosts. The only network access is the export of the spans.

## Functions

- `Start(ctx, serviceName, spanName) (context.Context, error)`:
    - Creates the tracer provider (sampler `AlwaysSample`), registers it and the W3C propagators (`TraceContext`, `Baggage`) globally and starts the root span with a new trace ID.
    - `serviceName` and `spanName` must not be empty. An empty value returns a `tracederrors.TracedErrorEmptyString` error (see [tracederrors](../tracederrors/README.md)). A `nil` context is replaced by `context.Background()`.
    - The resource attribute `service.name` is `serviceName` and can be overridden by `OTEL_SERVICE_NAME`.
    - Returns the context containing the root span.
    - Is idempotent: if a run is already started nothing is created and the context with the span of the started run is returned.
    - If an error is returned no run is started.
- `Finish(runErr error) error`:
    - Records `runErr` (if not `nil`) on the root span and marks the span as failed, ends the root span, flushes the pending spans and shuts down the tracer provider.
    - Is idempotent: without a started run it does nothing and returns `nil`.
    - Uses its own context with a timeout of 5 seconds, since the context of the run may already be cancelled.
    - Is safe for concurrent use.
- `GetTraceIdAndSpanId(ctx) (traceId, spanId string, found bool)`:
    - Returns the IDs of the span in `ctx`. If `ctx` contains no valid span, the IDs of the root span of the started run are returned.
    - `found` is `false` and both IDs are empty if there is neither a span in `ctx` nor a started run.
    - The trace ID has 32 and the span ID 16 lowercase hexadecimal characters (W3C Trace Context format). They are **not** formatted as UUID.

## Exporter

- The exporter is selected by the standard OpenTelemetry environment variables:

    | `OTEL_TRACES_EXPORTER` | Endpoint variable set | Result |
    |---|---|---|
    | unset or empty | no | No export. Spans are created, the trace ID is available. |
    | unset or empty | yes | OTLP over HTTP. |
    | `otlp` | any | OTLP over HTTP (default endpoint if none is set). |
    | `none` | any | No export. |
    | anything else | any | Error wrapping `ErrUnsupportedExporter`. |

- The endpoint variables are `OTEL_EXPORTER_OTLP_ENDPOINT` and `OTEL_EXPORTER_OTLP_TRACES_ENDPOINT`.
- Only the protocol `http/protobuf` is supported. Any other value of `OTEL_EXPORTER_OTLP_PROTOCOL` or `OTEL_EXPORTER_OTLP_TRACES_PROTOCOL` returns an error wrapping `ErrUnsupportedProtocol`. A typo or an unsupported protocol is never ignored silently.
- Use `errors.Is` (in tests `require.ErrorIs`) to check for the sentinel errors.
- All other settings (headers, timeout, certificates, compression) are read by the exporter from the `OTEL_EXPORTER_OTLP_*` variables.
- The spans are sent in batches. `Finish` flushes the pending spans. A failing export never fails the run.
- The sampler is always `AlwaysSample`. `OTEL_TRACES_SAMPLER` is not evaluated, since the trace ID of every run must be valid and every run must be traced.

## Usage in CLI commands

- The root command of the CLI calls `Start` once before executing the commands and `Finish` after the command returned. The context returned by `Start` is handed to `ExecuteContext`.
- The span name is the command path (e.g. `asciichgolangpublic files mkdir`). Arguments and flag values are **not** part of the span name or attributes, since they may contain secrets.
- A failure to start the tracing (invalid environment) fails the CLI fast. A failure to flush the spans at the end only prints a warning to `stderr` and does not change the exit code.
- `logging.LogFatal` calls `Finish` before it terminates the process, since `os.Exit` does not run deferred functions. This way the span of a failed run is exported as well.

## Testing

- All tests use the external test package `opentelemetryutils_test` and `require` (see [Testing](/AGENTS.md#testing)).
- Tests clear all `OTEL_*` variables used by this package with `t.Setenv` and finish the run with `t.Cleanup`.
- Implement unittests for:
    - `Start`: empty parameters, a `nil` context, valid trace and span IDs, idempotency and a new trace ID for every run.
    - `Finish`: without a run, idempotency, removal of the run and a recorded run error.
    - `GetTraceIdAndSpanId`: without a run, the fallback to the run and a child span.
    - The exporter: export to an `httptest` server, `OTEL_TRACES_EXPORTER=none`, unsupported protocol and unsupported exporter.
