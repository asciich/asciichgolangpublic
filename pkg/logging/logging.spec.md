# logging specifications

These are the specifications for the [`logging` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Overview

- The `logging` package is the single place for log output in this repository. Other packages must not call the standard library `log` package directly.
- In the default text mode every log message ends up in `Log`, which writes to the standard library logger and to all additionally registered loggers.
- All default logging can be switched to structured JSON output, see [JSON logging](#json-logging). This is done by a function call, the CLI flag `--log-json` or the environment variable `LOG_FORMAT=json`.
- In JSON mode every line contains the OpenTelemetry trace ID, see [Trace ID](#trace-id).
- The package offers two flavors of functions:
    - **Plain functions** (e.g. `LogInfo`, `LogInfof`) which always emit.
    - **Context functions** (`...ByCtx`, `...ByCtxf`) which respect the verbosity of the context, can be captured by a [`LogRecorder`](#logrecorder) and can set the change indicator.
- Library code uses the **context functions** (see the Logging section of the [AGENTS.md](/AGENTS.md)). Plain functions are meant for CLI wiring and for code without a context.

## Log levels and functions

| Level | Plain | Formatted | By context | By context formatted | Color |
|---|---|---|---|---|---|
| (base) | `Log` | - | `LogByCtx` | - | none |
| Info | `LogInfo` | `LogInfof` | `LogInfoByCtx` | `LogInfoByCtxf` | none |
| Good | `LogGood` | `LogGoodf` | `LogGoodByCtx` | `LogGoodByCtxf` | green |
| Changed | `LogChanged` | `LogChangedf` | `LogChangedByCtx` | `LogChangedByCtxf` | magenta |
| Warn | `LogWarn` | `LogWarnf` | `LogWarnByCtx` | `LogWarnByCtxf` | yellow |
| Error | `LogError` | `LogErrorf` | `LogErrorByCtx` | `LogErrorByCtxf` | red |
| Fatal | `LogFatal` | `LogFatalf` | - | - | red |
| Bold | `LogBold` | - | - | - | none |

Additional functions:

- `LogInfoWithLinePrefix` / `LogInfoWithLinePrefixf`: log a message where every line is prefixed with `<prefix>: `. The prefix is added with the [stringsutils](../datatypes/stringsutils/README.md) package.
- `LogFatalWithTrace` / `LogFatalWithTracef`: create a traced error using the [tracederrors](../tracederrors/README.md) package and log it as fatal.
- `LogGoError`: logs an `error` using `LogError`.
- `LogGoErrorFatal`: logs an `error` using `LogFatal`.
- `LogGoErrorFatalWithTrace`: wraps an `error` into a traced error using `tracederrors.TracedError(err)` and logs it with `LogGoErrorFatal`.
- `LogByChangeSummary` / `LogByChangeSummaryf`: use `LogChanged` if the given [changesummary](../changesummary/README.md) reports a change and `LogInfo` otherwise. A `nil` change summary counts as "no change".

### Semantics

- In the default text mode the messages of the level functions are delegated as follows:
    - `LogGood` colors the message and delegates to `LogInfo`.
    - `LogChanged`, `LogWarn`, `LogError` and `LogFatal` color the message and delegate to `Log`.
    - `LogBold` delegates to `Log`.
- In [JSON mode](#json-logging) the level functions write the JSON line directly and do not delegate.
- `LogFatal` and all `LogFatal...` functions terminate the process with exit code `1` after the message was logged. They are meant for CLI commands only. Library functions return the `error` instead (see [CLI Commands](/AGENTS.md#cli-commands)).
- Before the process is terminated, `LogFatal` ends the OpenTelemetry run with `opentelemetryutils.Finish`, so the root span of the failed run is ended and exported. The message is recorded as error on the span. A failure of the shutdown is ignored since the process terminates anyway.
- Formatted functions (`...f`) format with `fmt.Sprintf` and delegate to the corresponding plain function.
- The context formatted functions (`...ByCtxf`) format the message once, record the formatted message and delegate the formatted message to the plain level function (e.g. `LogWarn`).
- If a context formatted function (`...ByCtxf`) is called **without** arguments, the message is used as it is and is **not** interpreted as a format string. This way a message containing `%` is logged unchanged.
- Level semantics:
    - `Info`: the desired state is already in place or general progress information.
    - `Changed`: a change was performed (see "Idempotent functions" in the [AGENTS.md](/AGENTS.md#implementation)).
    - `Good`: a successful result which is worth highlighting.
    - `Warn`: something unexpected happened but the operation continues.
    - `Error`: an operation failed.

## JSON logging

Structured JSON logging is meant for cloud native environments (containers, Kubernetes, CI) where the logs are collected and parsed by tools like Fluent Bit, Vector, Loki, Elasticsearch, Datadog or the logging service of a cloud provider.

### Functions

- `EnableJsonLogging()` switches **all default logging** to JSON lines written to `stderr`.
- `EnableJsonLoggingToWriter(writer io.Writer) error` does the same but writes to the given writer. A `nil` writer returns a `tracederrors.TracedErrorNil("writer")` error and leaves the logging unchanged. This is meant for tests and for applications which embed the library.
- `EnableJsonLoggingByEnvironment() error` enables the JSON logging if the environment variable `LOG_FORMAT` requests it, see [Environment variable](#environment-variable).
- `DisableJsonLogging()` switches back to the default text logging.
- `IsJsonLoggingEnabled() bool` returns whether the JSON logging is enabled.
- All these functions:
    - Are idempotent.
    - Are safe for concurrent use, also while other goroutines are logging. (This differs from the [override functions](#override-mechanism).) `EnableJsonLoggingByEnvironment` is meant to be called once at startup.
    - Do not log anything themselves, since a log message would pollute the output stream while the format is switched.
- The default is the text logging. The library never enables the JSON logging implicitly and never reads the environment on its own (no `init` function). The JSON logging is only enabled by calling one of the functions above.
- The CLI flag `--log-json` and the environment variable `LOG_FORMAT=json` enable the JSON logging for all commands, see the [defaultclicommands](../defaultclicommands/README.md) specification.

### Environment variable

Many cloud native tools are configured by environment variables because the command line of a container is often hard to change. The environment variable `LOG_FORMAT` selects the log format:

| Value | Effect |
|---|---|
| `json` | Enables the JSON logging (to `stderr`), like `EnableJsonLogging()`. |
| `text` | The default text logging is requested. Nothing is changed. |
| unset or empty | Nothing is changed. |
| anything else | `EnableJsonLoggingByEnvironment` returns an error and leaves the logging unchanged. |

- The value is case insensitive and surrounding whitespace is ignored. `JSON` and ` json ` are the same as `json`.
- `EnableJsonLoggingByEnvironment` only **enables**. It never disables the JSON logging:
    - `text` does not switch off a JSON logging which was enabled by the application or by a flag.
    - If the JSON logging is already enabled, `json` changes nothing. In particular the writer of `EnableJsonLoggingToWriter` is kept.
- An unsupported value is an error and is not ignored silently, since a typo like `jsn` would otherwise go unnoticed in a production environment:
    - The returned error wraps the sentinel error `logging.ErrInvalidLogFormat`. Use `errors.Is` (in tests `require.ErrorIs`) to check for it.
    - The error message names the variable and the unsupported value. Supported values are listed in the message.
    - CLI commands fail fast (see [CLI Commands](/AGENTS.md#cli-commands)).
- The name of the variable is available as the constant `logging.EnvironmentVariableLogFormat`.
- The environment is read with `os.LookupEnv` and not with the [environmentvariables](../environmentvariables/README.md) package, since this package logs using the `logging` package and would create an import cycle.
- Precedence in the CLI: the environment variable is evaluated first, then the flag `--log-json`. Both only enable, so JSON logging is active if **either** requests it. There is no way to switch it off by a flag when `LOG_FORMAT=json` is set. Unset the variable instead.

### Format

The format follows the usual conventions of modern cloud native software ([Twelve-Factor App](https://12factor.net/logs) "logs as event streams" and the JSON Lines format):

- **Event stream on `stderr`:** `stdout` is reserved for the result of a command. This way `command > result.md` and pipes keep working. The log collector of the platform reads `stderr` like `stdout`.
- **One JSON object per line (JSON Lines):**
    - UTF-8, every line terminated by exactly one `\n`.
    - No pretty printing. Newlines and control characters inside of a message are escaped by the JSON encoding, so a multi-line message is still one line.
    - The encoding is done by the standard library (`log/slog` with the JSON handler). The output is always valid JSON.
- **Standard field names** as used by `log/slog`, zap, zerolog and understood by all common log collectors:

    | Field | Type | Description |
    |---|---|---|
    | `time` | string | Time of the event as RFC 3339 with nanoseconds in **UTC**, e.g. `2026-12-23T16:44:12.123456789Z`. |
    | `level` | string | Lowercase: `info`, `warn`, `error` or `fatal`. |
    | `msg` | string | The log message. It is not prefixed with a timestamp, level or color. |
    | `event` | string | Optional. Only present for the events `good` and `changed`. |
    | `prefix` | string | Optional. Only present if a line prefix is used, see `LogInfoWithLinePrefix`. |
    | `trace_id` | string | Optional. The OpenTelemetry trace ID, see [Trace ID](#trace-id). Present on every line as soon as OpenTelemetry is started. |
    | `span_id` | string | Optional. The OpenTelemetry span ID, see [Trace ID](#trace-id). Present together with `trace_id`. |

- **No colors:** no ANSI color codes are emitted in JSON mode, independent of the color setting.
- **No timestamp or file prefix of the standard library logger:** the line starts with `{`, so it can be parsed without preprocessing.
- **Synchronous and unbuffered:** every line is written before the logging function returns. A `fatal` message is not lost by the following `os.Exit(1)`. Concurrent writes never interleave: every line is complete.
- **Example:**
    ```json
    {"time":"2026-12-23T16:44:12.123456789Z","level":"warn","msg":"disk almost full","trace_id":"4bf92f3577b34da6a3ce929d0e0e4736","span_id":"00f067aa0ba902b7"}
    {"time":"2026-12-23T16:44:13.000000001Z","level":"info","msg":"file written","event":"changed","trace_id":"4bf92f3577b34da6a3ce929d0e0e4736","span_id":"00f067aa0ba902b7"}
    ```

### Trace ID

- In JSON mode every log line contains the `trace_id` and the `span_id` of OpenTelemetry (see [opentelemetryutils](../opentelemetryutils/README.md)).
    - The `trace_id` has 32 and the `span_id` 16 lowercase hexadecimal characters (W3C Trace Context format). They are **not** formatted as UUID.
    - This is implemented by wrapping the JSON handler of `log/slog`. The wrapper also keeps the IDs for loggers derived by `With` and `WithGroup`.
- The IDs are taken with `opentelemetryutils.GetTraceIdAndSpanId`:
    - If the context of the log call contains a span, its IDs are used.
    - Otherwise the IDs of the root span of the current run are used. The plain log functions and all `...ByCtx(f)` functions currently write the line without a context, so they use the IDs of the root span of the run.
    - If OpenTelemetry is not started (e.g. library code used without the CLI) the fields are omitted. Empty or zeroed IDs are never written.
- The CLI starts OpenTelemetry on every run, so all JSON log lines of one CLI run share the same `trace_id`.
- The trace ID is **not** written in the text mode and is not part of the message. The [LogRecorder](#logrecorder) records the plain message only.
- The `logging` package depends on `opentelemetryutils`. Therefore `opentelemetryutils` must never import the `logging` package.

### Mapping of the functions

| Function | `level` | Additional field |
|---|---|---|
| `Log`, `LogByCtx`, `LogBold` | `info` | - |
| `LogInfo...` | `info` | - |
| `LogInfoWithLinePrefix...` | `info` | `prefix` (the message itself is not prefixed) |
| `LogGood...` | `info` | `event` = `good` |
| `LogChanged...` | `info` | `event` = `changed` |
| `LogWarn...` | `warn` | - |
| `LogError...`, `LogGoError` | `error` | - |
| `LogFatal...`, `LogGoErrorFatal...` | `fatal` | - |

All of them additionally write `trace_id` and `span_id` as described in [Trace ID](#trace-id).

### Behavior

- Everything else stays as in the text mode:
    - The verbosity of the context, the [recording](#recording), the [change indicator](#change-indicator) and the `LogFatal` exit code `1`.
    - The [LogRecorder](#logrecorder) records the plain message and **not** the JSON line.
- Level functions write their JSON line directly. They do **not** delegate to other level functions or to `Log`. The override of `Log` or `LogInfo` is therefore not called by e.g. `LogWarn` in JSON mode. The override of the called function itself always takes precedence over the JSON output.
- The additionally registered loggers (see [Additional loggers](#additional-loggers)) are not written in JSON mode.
- The color setting is ignored in JSON mode. It is not changed by enabling or disabling the JSON logging.
- Secrets must not be logged. The rules of the [Security](#security) section apply unchanged.

## Override mechanism

- Every level can be replaced at runtime by an override function, e.g. `OverrideLogInfo`, `OverrideLogInfof` or `OverrideLogErrorByCtxf`. This is used by tests and by applications which embed the library and want to redirect the log output.
- Overrides are not meant to switch the output format. Use the [JSON logging](#json-logging) for this.
- If an override function is set:
    - It is called **instead of** the default implementation.
    - The default implementation is **not** executed afterwards. Every public function with an override hook must `return` directly after calling the override.
    - All parameters are handed over unchanged. For variadic functions the arguments are expanded (`args...`), never handed over as a single slice.
- Exception: `LogChangedByCtx` and `LogChangedByCtxf` set the change indicator **before** the override is called (see [Change indicator](#change-indicator)).
- Every public log function which has an override variable must be configurable by a matching public `Override<FunctionName>` function. A function must not check an override variable which can not be set from outside.
- The override of a level function receives the plain message without the color codes of its own level. If a level function delegates to another level function (e.g. `LogGood` to `LogInfo`), the override of the other level function receives the already colored message.
- Override functions are global state and not protected against concurrent access. They must be set once at startup (or at the beginning of a test) before any logging happens concurrently.

## Context functions

### Verbosity

- All `...ByCtx` and `...ByCtxf` functions (including `LogByCtx`) emit only if `contextutils.GetVerboseFromContext(ctx)` is `true` (see [contextutils](../contextutils/README.md)).
- In a silent context (e.g. `contextutils.ContextSilent()`) nothing is emitted and nothing is recorded. This includes the error level: `LogErrorByCtx` is silent in a silent context. Errors must always be returned to the caller as `error`.
- Exception: `LogChangedByCtx` and `LogChangedByCtxf` always set the change indicator, even in a silent context (see [Change indicator](#change-indicator)).
- The JSON logging does not change the verbosity rules. The CLI flags `--verbose` and `--log-json` are independent of each other.

### Line prefix

- `LogInfoByCtx` and `LogInfoByCtxf` read the line prefix with `contextutils.GetLogLinePrefixFromCtx`.
    - Empty prefix: the message is logged unchanged.
    - Non-empty prefix: in text mode every line of the message is prefixed with `<prefix>: `. In JSON mode the prefix is the field `prefix`.
- The other levels do not support a line prefix.

### Change indicator

- `LogChangedByCtx` and `LogChangedByCtxf` call `contextutils.SetChangeIndicator(ctx, true)`.
    - This allows callers to detect if a function changed something, see `contextutils.WithChangeIndicator` and `contextutils.IsChanged`.
    - The indicator is set in a silent context and also if an override function is installed.
- No other log function sets the change indicator.
- A function which performs a change **must** use `LogChangedByCtx...` for it so the indicator is set reliably.

### Recording

- If the context contains a [`LogRecorder`](#logrecorder), every message emitted by a context function is written to the recorder **before** it is emitted.
- The recorder receives the formatted message **without** color codes and **without** line prefix, followed by exactly one `\n`.
- `LogByCtx` is the context variant of `Log`: it records and emits the message. It follows the same verbosity rule as all other context functions.

## Color

- Color output is enabled by default.
- The color is controlled by:
    - `LogTurnOfColorOutput` disables the color.
    - `LogTurnOnColorOutput` enables the color.
- Color codes come from the [terminalcolors](../shellutils/terminalcolors/README.md) package. A colored message is `<color code><message><no color code>`.
- Color is applied exactly once per message: in the level function (`LogChanged`, `LogWarn`, `LogError`, `LogFatal`, `LogGood`). `Log` itself never adds colors.
- Color is applied after the override check of the level function (see [Override mechanism](#override-mechanism)).
- In [JSON mode](#json-logging) no color is applied.
- On Windows color is not implemented. `IsColorDisabled` always returns `true` there, so no color codes are emitted.
- `LogSettings`:
    - `NewLogSettings` returns settings with color enabled.
    - `SetColorDisabled(x)` and `SetColorEnabled(x)` are the inverse of each other.
    - `IsColorEnabled` and `IsColorDisabled` must always return the inverse of each other, on every platform. `GetColorDisabled` returns the raw configured value without taking the platform into account.

## Additional loggers

- In text mode `Log` writes every message to the standard library logger and to every logger registered in the global logger list.
- `EnableLoggingToUsersHome` is not implemented yet and returns a `tracederrors.TracedErrorNotImplemented()` error. Until it is re-implemented the disabled code must stay clearly marked with a `TODO`.
- When it is implemented again it must:
    - Use [nativefiles](../files/nativefiles/README.md) instead of `os.Create` / `os.MkdirAll` (see [Implementation](/AGENTS.md#implementation)).
    - Return the path of the created log file.
    - Be idempotent: the logger must not be registered twice for the same file.

## Security

- Messages must never contain secrets. URLs which may contain credentials are logged with `url.URL.Redacted()` (see [Logging and credentials](/AGENTS.md#logging-and-credentials)).
- The `logging` package does not mask secrets itself. This is the responsibility of the caller.

## LogRecorder

- The `LogRecorder` captures log messages in memory while still emitting them normally. This is useful for testing scenarios where you need to assert on log output.
    - Example usage:
        ```go
        ctx, logRecorder := logging.WithLogRecorder(ctx)
        logging.LogInfoByCtx(ctx, "operation completed successfully")
        require.Contains(t, logRecorder.String(), "operation completed successfully")
        ```
- `WithLogRecorder(ctx)` returns a child context holding a new recorder and the recorder itself.
    - A `nil` context is replaced by `context.Background()`.
    - The recorder is stored in the context. It is found by all context functions called with this context or one of its children.
    - If a child context creates its own recorder, only the innermost recorder receives the messages. The parent recorder does not.
- `LogRecorder.String()` returns all captured messages in the order they were logged. A new recorder returns an empty string.
- `LogRecorder.Write` implements `io.Writer`.
- `String()` and `Write()` are safe for concurrent use.
- All context functions record (see [Recording](#recording)). A silent context records nothing.

## Testing

- All tests use the external test package `logging_test` and `require` (see [Testing](/AGENTS.md#testing)).
- Implement unittests for the `LogRecorder`. The tests have to cover:
    - Captured messages of `LogInfoByCtx(f)`, `LogErrorByCtx(f)`, `LogWarnByCtx(f)`, `LogChangedByCtx(f)` and `LogGoodByCtx(f)`.
    - Multiple messages in the correct order.
    - A `nil` context.
    - An empty recorder returns an empty string.
    - A silent context records nothing.
    - Recorded messages contain no color codes.
    - A message with `%` and no arguments is recorded unchanged.
    - Nested recorders: only the innermost recorder records.
    - Concurrent logging into one recorder (run with the race detector).
- Implement unittests for `LogByCtx`: verbose and silent context.
- Implement unittests for the change indicator:
    - Info, warn, error and good messages do not set the indicator.
    - `LogChangedByCtx` and `LogChangedByCtxf` set the indicator, also in a silent context.
- Implement unittests for the override mechanism:
    - Every `Override...` function replaces the default behavior and the default is not executed.
    - Formatted overrides receive the expanded arguments.
    - Always restore the override with `defer` to keep tests independent.
- Implement unittests for the color handling:
    - Colored messages contain the color code of their level if color is enabled, none if disabled.
    - `IsColorEnabled` is the inverse of `IsColorDisabled`.
    - Restore the color setting with `defer`.
- Implement unittests for the JSON logging:
    - `EnableJsonLoggingToWriter` with a `nil` writer returns an error. Enabling, disabling and `IsJsonLoggingEnabled`.
    - Every level function writes one valid JSON line with the expected `level`, `msg` and `event`.
    - `time` is RFC 3339 in UTC.
    - No color codes are written, even if the color is enabled.
    - A multi-line message and a message with quotes is still one valid line.
    - The context functions write JSON, the recorder receives the plain message and a silent context writes nothing.
    - `LogInfoWithLinePrefix` writes the `prefix` field and an unchanged message.
    - An override function takes precedence over the JSON output.
    - After `DisableJsonLogging` the text logging is used again.
    - Concurrent logging produces only complete, valid lines (run with the race detector).
    - Always disable the JSON logging again with `t.Cleanup`.
    - The `fatal` level is not tested in process since `LogFatal` terminates the process.
- Implement unittests for the trace ID in the JSON logging. Start the run with `opentelemetryutils.Start` and finish it with `t.Cleanup`:
    - Every level function and the context functions write the `trace_id` and `span_id` of the run.
    - `trace_id` has 32 and `span_id` 16 lowercase hexadecimal characters.
    - The other fields are unchanged.
    - A new run has a new `trace_id`.
    - Without a started run the fields are omitted.
    - The text logging is not changed.
- Implement unittests for `EnableJsonLoggingByEnvironment`. Set the variable with `t.Setenv`:
    - Unset and empty `LOG_FORMAT` change nothing.
    - `json` enables the JSON logging, case insensitive and with surrounding whitespace.
    - `text` changes nothing and never disables an already enabled JSON logging.
    - `json` keeps the writer of an already enabled JSON logging.
    - An unsupported value returns an error matching `ErrInvalidLogFormat` and leaves the logging unchanged, also if the JSON logging is already enabled.
    - The package does not read the environment implicitly.
- Implement unittests for `LogByChangeSummary(f)`: `nil`, unchanged and changed summaries.
- Implement unittests for `LogInfoByCtx(f)` with a line prefix.
- Tests of the fatal functions must use the `OverrideLogFatal...` functions, since the default implementation terminates the process.
