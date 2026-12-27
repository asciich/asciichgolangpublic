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

func NewGetAvailableVersionCmd() *cobra.Command {
	const short = "Get the version of the update available for the Synology NAS."

	cmd := &cobra.Command{
		Use:   "get-available-version",
		Short: short,
		Long: short + `

The version of the available update is printed to stdout.
If no update is available nothing is printed and the exit code is 0.
Use 'is-update-available' to check if an update is available.

Checking for updates may require an account with administrator privileges.

The connection is configured using the environment variables
SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST and SYNOLOGY_NAS_INSECURE.

Usage:
    ` + os.Args[0] + ` storage synology nas get-available-version [--insecure]

Usage example:
    SYNOLOGY_NAS_USERNAME=admin SYNOLOGY_NAS_PASSWORD=secret SYNOLOGY_NAS_HOST=192.168.1.10 \
    ` + os.Args[0] + ` storage synology nas get-available-version --insecure
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			version := mustutils.Must(synologynasutils.GetAvailableVersionAsString(ctx, getConnectionOptions(cmd)))

			if version != "" {
				fmt.Println(version)
			}

			logging.LogInfoByCtxf(ctx, "Get available version of Synology NAS finished.")
		},
	}

	return cmd
}
