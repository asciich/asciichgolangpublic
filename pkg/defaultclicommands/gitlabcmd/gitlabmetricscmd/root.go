package gitlabmetricscmd

import (
	"github.com/spf13/cobra"
	"os"
)

func NewMetricsCmd() (cmd *cobra.Command) {
	const short = "Gitlab metrics related commands"

	cmd = &cobra.Command{
		Use:   "metrics",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` gitlab gitlabmetrics metrics`,
	}

	cmd.AddCommand(NewExposeMetricsCmd())

	return cmd
}
