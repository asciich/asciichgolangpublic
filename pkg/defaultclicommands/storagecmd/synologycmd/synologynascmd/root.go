package synologynascmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewNasCmd() *cobra.Command {
	const short = "Work with a Synology NAS / Disk Station."

	cmd := &cobra.Command{
		Use:   "nas",
		Short: short,
		Long: short + `

The connection is configured using environment variables:
    SYNOLOGY_NAS_USERNAME  Username used to log in (required).
    SYNOLOGY_NAS_PASSWORD  Password used to log in (required).
    SYNOLOGY_NAS_HOST      IP, hostname or URL of the NAS (optional).
                           Missing scheme defaults to 'https', missing port to '5001' and a missing host to 'diskstation'.
    SYNOLOGY_NAS_INSECURE  Set to 'true' to skip the TLS certificate verification (optional).
                           Same as the flag '--insecure'.

Usage:
    ` + os.Args[0] + ` storage synology nas <get-version> [flags]
`,
	}

	cmd.AddCommand(
		NewGetVersionCmd(),
	)

	addConnectionFlags(cmd)

	return cmd
}
