package terminalutils_test

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/terminalutils"
)

// This example shows how to decide between interactive and non interactive behavior.
//
// The result depends on how the program is started, so this example has no "// Output:" comment
// and is only compiled but not executed by `go test`.
func ExampleIsInteractive() {
	// Check if stdin is attached to a terminal.
	interactive, err := terminalutils.IsInteractive()
	if err != nil {
		fmt.Printf("Unable to determine if running interactively: %v\n", err)
		return
	}

	if interactive {
		// Started from a terminal: It's safe to prompt the user.
		fmt.Println("Running interactively. Prompting the user is possible.")
	} else {
		// Started with piped or redirected input, e.g. `echo hello | prog` or `prog < file.txt`.
		fmt.Println("Running non interactively. Read the input from stdin instead of prompting.")
	}
}
