package shellscriptutils_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
)

// Check if a global variable is defined in a shell script.
//
// This example has no "Output:" comment since it writes log messages. It is only compiled and not executed.
func ExampleVariableExists() {
	ctx := context.Background()

	// Create a small shell script to check:
	dir, err := os.MkdirTemp("", "shellscriptutils")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	scriptPath := filepath.Join(dir, "example.sh")
	script := "#!/bin/bash\nGREETING=\"hello world\"\n\nhello() {\n  LOCAL_ONLY=1\n}\n"

	err = os.WriteFile(scriptPath, []byte(script), 0o755)
	if err != nil {
		fmt.Println(err)
		return
	}

	// A global variable exists:
	exists, err := shellscriptutils.VariableExists(ctx, scriptPath, "GREETING")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(exists) // true

	// Variables inside functions and undefined variables do not exist:
	exists, err = shellscriptutils.VariableExists(ctx, scriptPath, "LOCAL_ONLY")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(exists) // false
}
