package smartcmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewSmartCmd() *cobra.Command {
	const short = "Check the health of storage devices using SMART data and export it for Prometheus."

	cmd := &cobra.Command{
		Use:   "smart",
		Short: short,
		Long: short + `

smartctl (smartmontools) is required. Usually root privileges are required to read the SMART data.

Usage:
    ` + os.Args[0] + ` storage smart <is-device-ok|read|export> [flags]
`,
	}

	cmd.AddCommand(
		NewIsDeviceOkCmd(),
		NewReadCmd(),
		NewExportCmd(),
	)

	return cmd
}
