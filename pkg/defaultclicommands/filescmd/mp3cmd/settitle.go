package mp3cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewSetTitleCmd() *cobra.Command {
	const short = "Set the title of an MP3 file."

	cmd := &cobra.Command{
		Use:   "set-title <mp3-path> <title>",
		Short: short,
		Long: short + `

All other tags and the audio data are preserved.
An MP3 file which already has this title is not modified.

Usage:
    ` + os.Args[0] + ` files mp3 set-title <mp3-path> <title>

Usage example:
    ` + os.Args[0] + ` files mp3 set-title song.mp3 "Some Title"
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 2 {
				logging.LogFatal("Please specify exactly the MP3 file and the title.")
			}

			mp3Path := args[0]
			title := args[1]

			mustutils.Must0(mp3utils.SetTitle(ctx, mp3Path, title))

			logging.LogGoodByCtxf(ctx, "Title of MP3 '%s' ensured to be '%s'.", mp3Path, title)
		},
	}

	return cmd
}
