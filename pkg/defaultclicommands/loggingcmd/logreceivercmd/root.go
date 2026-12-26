package logreceivercmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewLogReceiverCmd() *cobra.Command {
	const short = "Receive logs over TCP and/or UDP."

	cmd := &cobra.Command{
		Use:   "log-receiver",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` logging log-receiver <run> [flags]
`,
	}

	cmd.AddCommand(
		NewRunCmd(),
	)

	return cmd
}
