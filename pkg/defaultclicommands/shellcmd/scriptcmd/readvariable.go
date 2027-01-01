package scriptcmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
)

func NewReadVariableCmd() *cobra.Command {
	const short = "Print the value of a global variable of a shell script"

	cmd := &cobra.Command{
		Use:   "read-variable <script-path> <variable-name>",
		Short: short,
		Long: short + `

Variables inside functions are ignored.
If the variable is defined multiple times the last value is printed.
Fails if the variable is not defined. Use 'variable-exists' to check this first.

Usage:
    ` + os.Args[0] + ` shell script read-variable <script-path> <variable-name>

Usage example:
    ` + os.Args[0] + ` shell script read-variable ./install.sh VERSION
`,
		Args: cobra.ExactArgs(2),
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			scriptPath := args[0]
			varName := args[1]

			value := mustutils.Must(shellscriptutils.ReadVariableAsString(ctx, scriptPath, varName))

			fmt.Println(value)
		},
	}

	return cmd
}
