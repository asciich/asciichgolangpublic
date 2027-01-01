package scriptcmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewScriptCmd() *cobra.Command {
	const short = "Handle shell scripts"

	cmd := &cobra.Command{
		Use:   "script",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` shell script <read-variable|write-variable|variable-exists> [flags]
`,
	}

	cmd.AddCommand(
		NewReadVariableCmd(),
		NewWriteVariableCmd(),
		NewVariableExistsCmd(),
	)

	return cmd
}
