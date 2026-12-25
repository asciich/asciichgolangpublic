# cobrautils package

Helper functions for working with [cobra](https://github.com/spf13/cobra) commands.

- `GetCommandPath`: returns the path of the command which is executed for the given arguments (e.g. `mytool files mkdir`) without executing it. Arguments and flag values are never part of the result, so it is safe to use as the name of an OpenTelemetry span (see [opentelemetryutils](../opentelemetryutils/README.md)).
- `GenerateMarkdownDocumentation`: generates the Markdown command line reference of a cobra command tree.

## Usage

```go
import (
    "github.com/asciich/asciichgolangpublic/pkg/cobrautils"
)

rootCmd := NewRootCmd()

// Resolve the command for the arguments of the process, e.g. "mytool files mkdir".
commandPath := cobrautils.GetCommandPath(rootCmd, os.Args[1:])
```

## Examples

- [Example_GetCommandPath_test.go](Example_GetCommandPath_test.go)

## Specifications

For specifications see [cobrautils.spec.md](cobrautils.spec.md)
