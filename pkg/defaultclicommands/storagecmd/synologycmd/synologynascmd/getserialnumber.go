package synologynascmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func NewGetSerialNumberCmd() *cobra.Command {
	const short = "Get the serial number of the Synology NAS."

	cmd := &cobra.Command{
		Use:   "get-serial-number",
		Short: short,
		Long: short + `

The serial number is printed to stdout.

An account which is not an administrator is sufficient.

The connection is configured using the environment variables
SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.

Usage:
    ` + os.Args[0] + ` storage synology nas get-serial-number [--insecure] [--session <Core|FileStation>]

Usage example:
    SYNOLOGY_NAS_USERNAME=admin SYNOLOGY_NAS_PASSWORD=secret SYNOLOGY_NAS_HOST=192.168.1.10 \
    ` + os.Args[0] + ` storage synology nas get-serial-number --insecure
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			serialNumber := mustutils.Must(synologynasutils.GetSerialNumber(ctx, getConnectionOptions(cmd)))

			fmt.Println(serialNumber)

			logging.LogInfoByCtxf(ctx, "Get serial number of Synology NAS finished.")
		},
	}

	return cmd
}
