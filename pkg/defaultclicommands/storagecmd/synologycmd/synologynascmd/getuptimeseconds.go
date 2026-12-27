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

func NewGetUptimeSecondsCmd() *cobra.Command {
	const short = "Get the uptime of the Synology NAS in seconds."

	cmd := &cobra.Command{
		Use:   "get-uptime-seconds",
		Short: short,
		Long: short + `

The seconds since the last boot are printed to stdout as whole number.

An account which is not an administrator is sufficient.

The connection is configured using the environment variables
SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.

Usage:
    ` + os.Args[0] + ` storage synology nas get-uptime-seconds [--insecure] [--session <Core|FileStation>]

Usage example:
    SYNOLOGY_NAS_USERNAME=admin SYNOLOGY_NAS_PASSWORD=secret SYNOLOGY_NAS_HOST=192.168.1.10 \
    ` + os.Args[0] + ` storage synology nas get-uptime-seconds --insecure
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			uptimeSeconds := mustutils.Must(synologynasutils.GetUptimeSeconds(ctx, getConnectionOptions(cmd)))

			fmt.Println(uptimeSeconds)

			logging.LogInfoByCtxf(ctx, "Get uptime of Synology NAS finished.")
		},
	}

	return cmd
}
