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

## Specifications

For specifications see [logging.spec.md](logging.spec.md)
