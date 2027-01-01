package scriptcmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
)

func NewWriteVariableCmd() *cobra.Command {
	const short = "Set a global string variable of a shell script"

	cmd := &cobra.Command{
		Use:   "write-variable <script-path> <variable-name> <value>",
		Short: short,
		Long: short + `

If the variable does not exist it is added to the variable declaration on top of the script.
If the variable is defined multiple times the last definition is overwritten.
The value is always written single quoted.

Usage:
    ` + os.Args[0] + ` shell script write-variable <script-path> <variable-name> <value>

Usage example:
    ` + os.Args[0] + ` shell script write-variable ./install.sh VERSION 2.0
`,
		Args: cobra.ExactArgs(3),
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			scriptPath := args[0]
			varName := args[1]
			value := args[2]

			mustutils.Must0(shellscriptutils.WriteStringVariable(ctx, scriptPath, varName, value))

			logging.LogGoodByCtxf(ctx, "Variable '%s' in shell script '%s' ensured to be set.", varName, scriptPath)
		},
	}

	return cmd
}
