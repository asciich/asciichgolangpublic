package monitoringcmd

import (
	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/monitoringcmd/prometheuscmd"
	"os"
)

func NewMonitoringCmd() (cmd *cobra.Command) {
	const short = "Monitoring related commands."

	cmd = &cobra.Command{
		Use:   "monitoring",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` monitoring monitoring`,
	}

	cmd.AddCommand(prometheuscmd.NewPrometheusCmd())

	return cmd
}
