# logging specifications

These are the specifications for the [`logging` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Overview

- The `logging` package is the single place for log output in this repository. Other packages must not call the standard library `log` package directly.
- Every log message ends up in `Log`, which writes to the standard library logger and to all additionally registered loggers.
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

- Messages of the level functions are delegated as follows:
    - `LogGood` colors the message and delegates to `LogInfo`.
    - `LogChanged`, `LogWarn`, `LogError` and `LogFatal` color the message and delegate to `Log`.
    - `LogBold` delegates to `Log`.
- `LogFatal` and all `LogFatal...` functions terminate the process with exit code `1` after the message was logged. They are meant for CLI commands only. Library functions return the `error` instead (see [CLI Commands](/AGENTS.md#cli-commands)).
- Formatted functions (`...f`) format with `fmt.Sprintf` and delegate to the corresponding plain function.
- The context formatted functions (`...ByCtxf`) format the message once, record the formatted message and delegate the formatted message to the plain level function (e.g. `LogWarn`).
- If a context formatted function (`...ByCtxf`) is called **without** arguments, the message is used as it is and is **not** interpreted as a format string. This way a message containing `%` is logged unchanged.
- Level semantics:
    - `Info`: the desired state is already in place or general progress information.
    - `Changed`: a change was performed (see "Idempotent functions" in the [AGENTS.md](/AGENTS.md#implementation)).
    - `Good`: a successful result which is worth highlighting.
    - `Warn`: something unexpected happened but the operation continues.
    - `Error`: an operation failed.

## Override mechanism

- Every level can be replaced at runtime by an override function, e.g. `OverrideLogInfo`, `OverrideLogInfof` or `OverrideLogErrorByCtxf`. This is used by tests and by applications which embed the library and want to redirect the log output.
- If an override function is set:
    - It is called **instead of** the default implementation.
    - The default implementation is **not** executed afterwards. Every public function with an override hook must `return` directly after calling the override.
    - All parameters are handed over unchanged. For variadic functions the arguments are expanded (`args...`), never handed over as a single slice.
- Exception: `LogChangedByCtx` and `LogChangedByCtxf` set the change indicator **before** the override is called (see [Change indicator](#change-indicator)).
- Every public log function which has an override variable must be configurable by a matching public `Override...` function. A function must not check an override variable which can not be set from outside.
- The override of a level function receives the plain message without the color codes of its own level. If a level function delegates to another level function (e.g. `LogGood` to `LogInfo`), the override of the other level function receives the already colored message.
- Override functions are global state and not protected against concurrent access. They must be set once at startup (or at the beginning of a test) before any logging happens concurrently.

## Context functions

### Verbosity

- All `...ByCtx` and `...ByCtxf` functions (including `LogByCtx`) emit only if `contextutils.GetVerboseFromContext(ctx)` is `true` (see [contextutils](../contextutils/README.md)).
- In a silent context (e.g. `contextutils.ContextSilent()`) nothing is emitted and nothing is recorded. This includes the error level: `LogErrorByCtx` is silent in a silent context. Errors must always be returned to the caller as `error`.
- Exception: `LogChangedByCtx` and `LogChangedByCtxf` always set the change indicator, even in a silent context (see [Change indicator](#change-indicator)).

### Line prefix

- `LogInfoByCtx` and `LogInfoByCtxf` read the line prefix with `contextutils.GetLogLinePrefixFromCtx`.
    - Empty prefix: the message is logged unchanged.
    - Non-empty prefix: every line of the message is prefixed with `<prefix>: `.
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
- On Windows color is not implemented. `IsColorDisabled` always returns `true` there, so no color codes are emitted.
- `LogSettings`:
    - `NewLogSettings` returns settings with color enabled.
    - `SetColorDisabled(x)` and `SetColorEnabled(x)` are the inverse of each other.
    - `IsColorEnabled` and `IsColorDisabled` must always return the inverse of each other, on every platform. `GetColorDisabled` returns the raw configured value without taking the platform into account.

## Additional loggers

- `Log` writes every message to the standard library logger and to every logger registered in the global logger list.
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
- Implement unittests for `LogByChangeSummary(f)`: `nil`, unchanged and changed summaries.
- Implement unittests for `LogInfoByCtx(f)` with a line prefix.
- Tests of the fatal functions must use the `OverrideLogFatal...` functions, since the default implementation terminates the process.
