package shellscriptutils_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
)

// Read a global variable out of a shell script.
//
// This example has no "Output:" comment since it writes log messages. It is only compiled and not executed.
func ExampleReadVariableAsString() {
	ctx := context.Background()

	// Create a small shell script to read from:
	dir, err := os.MkdirTemp("", "shellscriptutils")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	scriptPath := filepath.Join(dir, "example.sh")
	script := "#!/bin/bash\nGREETING=\"hello world\"\n\nhello() {\n  GREETING=ignored\n}\n"

	err = os.WriteFile(scriptPath, []byte(script), 0o755)
	if err != nil {
		fmt.Println(err)
		return
	}

	// Variables inside functions are ignored. If a variable is defined multiple times the last value is returned.
	value, err := shellscriptutils.ReadVariableAsString(ctx, scriptPath, "GREETING")
	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println(value) // hello world
}
