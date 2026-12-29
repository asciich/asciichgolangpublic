package mp3cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewSetArtistCmd() *cobra.Command {
	const short = "Set the artist of an MP3 file."

	cmd := &cobra.Command{
		Use:   "set-artist <mp3-path> <artist>",
		Short: short,
		Long: short + `

All other tags and the audio data are preserved.
An MP3 file which already has this artist is not modified.

Usage:
    ` + os.Args[0] + ` files mp3 set-artist <mp3-path> <artist>

Usage example:
    ` + os.Args[0] + ` files mp3 set-artist song.mp3 "Some Artist"
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 2 {
				logging.LogFatal("Please specify exactly the MP3 file and the artist.")
			}

			mp3Path := args[0]
			artist := args[1]

			mustutils.Must0(mp3utils.SetArtist(ctx, mp3Path, artist))

			logging.LogGoodByCtxf(ctx, "Artist of MP3 '%s' ensured to be '%s'.", mp3Path, artist)
		},
	}

	return cmd
}
