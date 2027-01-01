package scriptcmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
)

func NewVariableExistsCmd() *cobra.Command {
	const short = "Print true if a global variable is defined in a shell script, otherwise false"

	cmd := &cobra.Command{
		Use:   "variable-exists <script-path> <variable-name>",
		Short: short,
		Long: short + `

Variables inside functions are ignored.
A variable with an empty value exists.
The script is not changed.

Usage:
    ` + os.Args[0] + ` shell script variable-exists <script-path> <variable-name>

Usage example:
    ` + os.Args[0] + ` shell script variable-exists ./install.sh VERSION
`,
		Args: cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			scriptPath := args[0]
			varName := args[1]

			exists := mustutils.Must(shellscriptutils.VariableExists(ctx, scriptPath, varName))

			fmt.Println(exists)
		},
	}

	return cmd
}
