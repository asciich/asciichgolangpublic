# terminalutils

The `terminalutils` package provides helpers to work with the terminal the current process is running in.

## Functions

- `IsInteractive() (bool, error)`: Returns `true` if the process is running in an interactive terminal (stdin is a terminal), `false` if stdin is a pipe, a redirected file or another non terminal device like `/dev/null`.

## Usage

```golang
package main

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/terminalutils"
)

func main() {
	interactive, err := terminalutils.IsInteractive()
	if err != nil {
		panic(err)
	}

	if interactive {
		fmt.Println("Running interactively.")
	} else {
		fmt.Println("Running non interactively.")
	}
}
```

## Examples

- [Example_IsInteractive_test.go](Example_IsInteractive_test.go)

## Specifications

For specifications see [terminalutils.spec.md](terminalutils.spec.md)
