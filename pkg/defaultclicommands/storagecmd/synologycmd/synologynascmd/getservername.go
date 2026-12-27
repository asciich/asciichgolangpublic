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

func NewGetServerNameCmd() *cobra.Command {
	const short = "Get the server name (host name) of the Synology NAS."

	cmd := &cobra.Command{
		Use:   "get-server-name",
		Short: short,
		Long: short + `

The server name is printed to stdout.

Reading the server name is expected to require an account with administrator privileges.

The connection is configured using the environment variables
SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.

Usage:
    ` + os.Args[0] + ` storage synology nas get-server-name [--insecure] [--session <Core|FileStation>]

Usage example:
    SYNOLOGY_NAS_USERNAME=admin SYNOLOGY_NAS_PASSWORD=secret SYNOLOGY_NAS_HOST=192.168.1.10 \
    ` + os.Args[0] + ` storage synology nas get-server-name --insecure
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			serverName := mustutils.Must(synologynasutils.GetServerName(ctx, getConnectionOptions(cmd)))

			fmt.Println(serverName)

			logging.LogInfoByCtxf(ctx, "Get server name of Synology NAS finished.")
		},
	}

	return cmd
}
