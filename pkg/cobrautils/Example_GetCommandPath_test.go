package cobrautils_test

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/cobrautils"
)

// GetCommandPath resolves the command for the given arguments without executing it.
// It returns only the names of the commands. Arguments and flag values are never part of the result.
// This makes the result safe to use as name of an OpenTelemetry span.
func ExampleGetCommandPath() {
	// Build a small command tree: mytool -> files -> mkdir
	mkdirCmd := &cobra.Command{
		Use: "mkdir <path>",
		Run: func(cmd *cobra.Command, args []string) {},
	}

	filesCmd := &cobra.Command{Use: "files"}
	filesCmd.AddCommand(mkdirCmd)

	rootCmd := &cobra.Command{Use: "mytool"}
	rootCmd.AddCommand(filesCmd)

	// Positional arguments and flag values (here a token) are not part of the command path.
	fmt.Println(cobrautils.GetCommandPath(rootCmd, []string{"files", "mkdir", "/tmp/data", "--token", "secret"}))

	// An unknown command below a known command returns the known command.
	fmt.Println(cobrautils.GetCommandPath(rootCmd, []string{"files", "unknown"}))

	// An unknown command at the root returns the root command.
	fmt.Println(cobrautils.GetCommandPath(rootCmd, []string{"unknown"}))

	// Output:
	// mytool files mkdir
	// mytool files
	// mytool
}
