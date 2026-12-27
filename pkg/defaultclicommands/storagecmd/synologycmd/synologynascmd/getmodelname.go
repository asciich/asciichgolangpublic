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

func NewGetModelNameCmd() *cobra.Command {
	const short = "Get the model name of the Synology NAS."

	cmd := &cobra.Command{
		Use:   "get-model-name",
		Short: short,
		Long: short + `

The model name (e.g. 'DS920+') is printed to stdout.

An account which is not an administrator is sufficient.

The connection is configured using the environment variables
SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.

Usage:
    ` + os.Args[0] + ` storage synology nas get-model-name [--insecure] [--session <Core|FileStation>]

Usage example:
    SYNOLOGY_NAS_USERNAME=admin SYNOLOGY_NAS_PASSWORD=secret SYNOLOGY_NAS_HOST=192.168.1.10 \
    ` + os.Args[0] + ` storage synology nas get-model-name --insecure
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			modelName := mustutils.Must(synologynasutils.GetModelName(ctx, getConnectionOptions(cmd)))

			fmt.Println(modelName)

			logging.LogInfoByCtxf(ctx, "Get model name of Synology NAS finished.")
		},
	}

	return cmd
}
