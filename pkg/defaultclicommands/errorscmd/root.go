package errorscmd

import (
	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/errorscmd/tracederrorscmd"
	"os"
)

func NewErrorsCmd() (errorsCmd *cobra.Command) {
	const short = "Error and Error handling related commands"

	errorsCmd = &cobra.Command{
		Use:   "errors",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` errors errors`,
	}

	errorsCmd.AddCommand(
		tracederrorscmd.NewTracedErrorsCmd(),
	)

	return errorsCmd
}
