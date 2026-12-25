# cobrautils specifications

These are the specifications for the [`cobrautils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Overview

- The `cobrautils` package contains reusable helpers for [cobra](https://github.com/spf13/cobra) command trees. It can be used by the CLI of this repository and by applications using this repository as a library.
- The package operates purely on in-memory data (no file or remote host access). It therefore does not need `native...` / `commandexecutor...` dual implementations (see [Package Organization](/AGENTS.md#package-organization-native-and-commandexecutor-implementations)).
- The package does not import the [logging](../logging/README.md) package and does not import [opentelemetryutils](../opentelemetryutils/README.md). The caller decides what to do with the result.

## Functions

### GetCommandPath

`GetCommandPath(rootCmd *cobra.Command, args []string) string`

- Returns the path of the command which is selected by `args`, e.g. `mytool files mkdir`.
- The command is resolved with `cobra.Command.Find`. It is **never executed**: no `Run`, `PreRun` or `PersistentPreRun` hook is called and no flag is parsed into a command.
- Typical usage: the name of the root span of the OpenTelemetry run (see [opentelemetryutils](../opentelemetryutils/README.md)) is the command path. `args` are the arguments of the process without the program name (`os.Args[1:]`).

Resolution rules:

| Arguments | Result |
|---|---|
| `nil` or empty | Path of the root command. |
| Names of nested subcommands | Path of the deepest matching command. |
| Subcommand followed by positional arguments | Path of the subcommand. The positional arguments are not part of the result. |
| Flags and flag values | Not part of the result. They are skipped while resolving the command. |
| Alias of a command | Path with the real name of the command, not the alias. |
| Unknown command directly below the root command | Path of the root command. |
| Unknown command below a subcommand | Path of that subcommand. |
| Root command without subcommands | Path of the root command, the arguments are ignored. |

- Only the names of the commands are used (`cobra.Command.Name()`). The usage arguments of the `Use` field (e.g. `mkdir <path>` or `mytool [command]`) are not part of the result.
- **No secrets:** arguments and flag values are never part of the result, since they may contain secrets. This allows using the result in spans and logs. The rule of the [opentelemetryutils](../opentelemetryutils/README.md) specification applies: arguments and flag values are not part of the span name.
- The resolution follows the rules of cobra. Flags have to be registered on the commands so cobra can tell a flag value from a command name. For example a registered boolean flag in front of a command takes no value.
- The function never returns an empty string for a valid root command. If the command can not be resolved the path of the root command is returned.
- `rootCmd` must not be `nil`. The function has no `error` return value because the typical caller is the CLI entry point and the result is only used as a name. A `nil` command is a programming mistake.

### GenerateMarkdownDocumentation

`GenerateMarkdownDocumentation(name string, cmd *cobra.Command) (string, error)`

- Generates the Markdown command line reference of the command tree of `cmd` using `cobradoc`.
- A `nil` command returns a `tracederrors.TracedErrorNil("cmd")` error and an empty `name` returns a `tracederrors.TracedErrorEmptyString("name")` error (see [tracederrors](../tracederrors/README.md)).
- An error of `cobradoc` is returned as traced error.

## Examples

- `Example_GetCommandPath_test.go` documents `GetCommandPath`.

## Testing

- All tests use the external test package `cobrautils_test` and `require` (see [Testing](/AGENTS.md#testing)).
- The tests build their own small command tree (root, subcommand, nested subcommand with alias, registered flags). They do not depend on other packages of this repository.
- Implement unittests for `GetCommandPath`. The tests have to cover:
    - `nil` and empty arguments return the root command.
    - A subcommand and a nested subcommand.
    - Positional arguments are not part of the result.
    - Flag values (separate argument and `--flag=value`) are not part of the result.
    - A registered boolean flag in front of the command.
    - An alias resolves to the real command name.
    - An unknown command at the root and an unknown command below a subcommand.
    - The usage arguments of the `Use` field are not part of the result.
    - The resolved command is not executed.
    - No secret (positional argument or flag value) is part of the result.
    - A root command without subcommands.
- The example `ExampleGetCommandPath` has an `// Output:` comment and is therefore executed as test.
- Run `go vet` on the package after changing tests or examples.
