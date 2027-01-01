package shellscriptutils_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
)

// Set a global variable of a shell script.
//
// This example has no "Output:" comment since it writes log messages. It is only compiled and not executed.
func ExampleWriteStringVariable() {
	ctx := context.Background()

	// Create a small shell script to modify:
	dir, err := os.MkdirTemp("", "shellscriptutils")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer os.RemoveAll(dir)

	scriptPath := filepath.Join(dir, "example.sh")

	err = os.WriteFile(scriptPath, []byte("#!/bin/bash\nVERSION=1.0\n\necho \"$VERSION\"\n"), 0o755)
	if err != nil {
		fmt.Println(err)
		return
	}

	// An existing variable is overwritten. A missing variable is added to the variable declaration on top of the script.
	// Calling the function again with the same value does not change the script.
	err = shellscriptutils.WriteStringVariable(ctx, scriptPath, "VERSION", "2.0")
	if err != nil {
		fmt.Println(err)
		return
	}

	err = shellscriptutils.WriteStringVariable(ctx, scriptPath, "NAME", "it's me")
	if err != nil {
		fmt.Println(err)
		return
	}

	// The script now starts with:
	//   #!/bin/bash
	//   VERSION='2.0'
	//   NAME='it'\''s me'
}
