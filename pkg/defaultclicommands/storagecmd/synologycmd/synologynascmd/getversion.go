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

func NewGetVersionCmd() *cobra.Command {
	const short = "Get the currently running version of the Synology NAS."

	cmd := &cobra.Command{
		Use:   "get-version",
		Short: short,
		Long: short + `

The version is printed to stdout.

The connection is configured using the environment variables
SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST and SYNOLOGY_NAS_INSECURE.

Usage:
    ` + os.Args[0] + ` storage synology nas get-version [--insecure]

Usage example:
    SYNOLOGY_NAS_USERNAME=admin SYNOLOGY_NAS_PASSWORD=secret SYNOLOGY_NAS_HOST=192.168.1.10 \
    ` + os.Args[0] + ` storage synology nas get-version --insecure
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			version := mustutils.Must(synologynasutils.GetVersionAsString(ctx, getConnectionOptions(cmd)))

			fmt.Println(version)

			logging.LogInfoByCtxf(ctx, "Get version of Synology NAS finished.")
		},
	}

	return cmd
}
