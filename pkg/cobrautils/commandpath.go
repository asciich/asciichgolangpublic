package cobrautils

import "github.com/spf13/cobra"

// GetCommandPath returns the path of the command which is executed for the given arguments,
// e.g. "asciichgolangpublic files mkdir". It is used as the name of the root span.
//
// The command is resolved by cobra without executing it. Only the command names are used,
// never the arguments or flag values since they may contain secrets.
// If the command can not be resolved the path of the root command is returned.
//
// The rootCmd must not be nil.
func GetCommandPath(rootCmd *cobra.Command, args []string) string {
	found, _, err := rootCmd.Find(args)
	if err != nil || found == nil {
		return rootCmd.CommandPath()
	}

	return found.CommandPath()
}
