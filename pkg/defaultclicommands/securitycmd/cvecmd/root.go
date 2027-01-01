package cvecmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewCveCmd() *cobra.Command {
	const short = "CVE (Common Vulnerabilities and Exposures) related commands."

	cmd := &cobra.Command{
		Use:   "cve",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` security cve <get-information> [flags]
`,
	}

	cmd.AddCommand(
		NewGetInformationCmd(),
	)

	return cmd
}
