# shellscriptutils

Read, check and write global variables of shell scripts.

Variables inside functions are ignored. If a variable is defined multiple times the last definition wins.

## Usage

```golang
package main

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
)

func main() {
	ctx := context.Background()

	err := shellscriptutils.WriteStringVariable(ctx, "/path/to/script.sh", "GREETING", "hello world")
	if err != nil {
		panic(err)
	}

	exists, err := shellscriptutils.VariableExists(ctx, "/path/to/script.sh", "GREETING")
	if err != nil {
		panic(err)
	}

	if exists {
		value, err := shellscriptutils.ReadVariableAsString(ctx, "/path/to/script.sh", "GREETING")
		if err != nil {
			panic(err)
		}

		println(value) // hello world
	}
}
```

## Implementations

- [genericshellscriptutils](genericshellscriptutils/README.md): Parsing and editing of the script content in memory. Used by all implementations.
- [nativeshellscriptutils](nativeshellscriptutils/README.md): Works on the local machine.
- [commandexecutorshellscriptutils](commandexecutorshellscriptutils/README.md): Works on every machine reachable by a command executor (e.g. over SSH).

The functions in this package delegate to the native implementation.

## Examples

- [ExampleReadVariableAsString](Example_ReadVariableAsString_test.go)
- [ExampleVariableExists](Example_VariableExists_test.go)
- [ExampleWriteStringVariable](Example_WriteStringVariable_test.go)

## Specifications

For specifications see [shellscriptutils.spec.md](shellscriptutils.spec.md)
