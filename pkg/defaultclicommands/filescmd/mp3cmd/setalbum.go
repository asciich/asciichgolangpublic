package mp3cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewSetAlbumCmd() *cobra.Command {
	const short = "Set the album of an MP3 file."

	cmd := &cobra.Command{
		Use:   "set-album <mp3-path> <album>",
		Short: short,
		Long: short + `

All other tags and the audio data are preserved.
An MP3 file which already has this album is not modified.

Usage:
    ` + os.Args[0] + ` files mp3 set-album <mp3-path> <album>

Usage example:
    ` + os.Args[0] + ` files mp3 set-album song.mp3 "Some Album"
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 2 {
				logging.LogFatal("Please specify exactly the MP3 file and the album.")
			}

			mp3Path := args[0]
			album := args[1]

			mustutils.Must0(mp3utils.SetAlbum(ctx, mp3Path, album))

			logging.LogGoodByCtxf(ctx, "Album of MP3 '%s' ensured to be '%s'.", mp3Path, album)
		},
	}

	return cmd
}
