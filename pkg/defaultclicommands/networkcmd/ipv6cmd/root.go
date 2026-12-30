package ipv6cmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewIpv6Cmd() *cobra.Command {
	const short = "IPv6 related commands."

	cmd := &cobra.Command{
		Use:   "ipv6",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` network ipv6 <is-enabled|disable> [flags]`,
	}

	cmd.AddCommand(
		NewDisableCmd(),
		NewIsEnabledCmd(),
	)

	return cmd
}
