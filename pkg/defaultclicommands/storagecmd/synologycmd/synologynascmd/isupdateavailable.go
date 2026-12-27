package synologynascmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func NewIsUpdateAvailableCmd() *cobra.Command {
	const short = "Check if an update is available for the Synology NAS."

	cmd := &cobra.Command{
		Use:   "is-update-available",
		Short: short,
		Long: short + `

Prints 'true' to stdout if an update is available and 'false' otherwise.
Nothing else is printed to stdout. The exit code is 0 in both cases.
The exit code is not 0 if the check itself failed.

Checking for updates may require an account with administrator privileges.

The connection is configured using the environment variables
SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST and SYNOLOGY_NAS_INSECURE.

Usage:
    ` + os.Args[0] + ` storage synology nas is-update-available [--insecure]

Usage example:
    SYNOLOGY_NAS_USERNAME=admin SYNOLOGY_NAS_PASSWORD=secret SYNOLOGY_NAS_HOST=192.168.1.10 \
    ` + os.Args[0] + ` storage synology nas is-update-available --insecure
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			updateAvailable := mustutils.Must(synologynasutils.IsUpdateAvailable(ctx, getConnectionOptions(cmd)))

			fmt.Println(updateAvailable)
		},
	}

	return cmd
}
