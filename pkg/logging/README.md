# logging package

Provides logging functionality for the application.

## JSON logging

By default the logs are human readable text. For cloud native environments all logging can be switched to JSON lines (one JSON object per line) written to `stderr`:

```go
import "github.com/asciich/asciichgolangpublic/pkg/logging"

logging.EnableJsonLogging()
logging.LogWarn("disk almost full")
// {"time":"2026-12-23T16:44:12.123456789Z","level":"warn","msg":"disk almost full"}
```

The format can also be selected by the environment variable `LOG_FORMAT`. Call `logging.EnableJsonLoggingByEnvironment()` once at startup:

```bash
LOG_FORMAT=json my-cli files mkdir /tmp/test
```

Supported values are `json` and `text` (case insensitive). Any other value is an error.

All commands of the [defaultclicommands](../defaultclicommands/README.md) offer the flag `--log-json` and honor `LOG_FORMAT`.

### Trace ID

If OpenTelemetry is started (see [opentelemetryutils](../opentelemetryutils/README.md)) every JSON log line contains the `trace_id` and the `span_id`. The CLI starts OpenTelemetry on every run, so all log lines of one run share the same `trace_id`:

```json
{"time":"2026-12-25T12:00:00.123456789Z","level":"info","msg":"file written","trace_id":"4bf92f3577b34da6a3ce929d0e0e4736","span_id":"00f067aa0ba902b7"}
```

## Specifications

For specifications see [logging.spec.md](logging.spec.md)
