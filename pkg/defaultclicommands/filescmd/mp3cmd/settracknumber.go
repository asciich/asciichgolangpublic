package mp3cmd

import (
	"os"
	"strconv"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewSetTrackNumberCmd() *cobra.Command {
	const short = "Set the track number of an MP3 file."

	cmd := &cobra.Command{
		Use:   "set-track-number <mp3-path> <track-number>",
		Short: short,
		Long: short + `

The track number must be greater than or equal to 1.
An already existing total number of tracks is preserved (e.g. '3/10' becomes '4/10' for track number 4).
All other tags and the audio data are preserved.
An MP3 file which already has this track number is not modified.

Usage:
    ` + os.Args[0] + ` files mp3 set-track-number <mp3-path> <track-number>

Usage example:
    ` + os.Args[0] + ` files mp3 set-track-number song.mp3 3
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 2 {
				logging.LogFatal("Please specify exactly the MP3 file and the track number.")
			}

			mp3Path := args[0]
			track := mustutils.Must(strconv.Atoi(args[1]))

			mustutils.Must0(mp3utils.SetTrackNumber(ctx, mp3Path, track))

			logging.LogGoodByCtxf(ctx, "Track number of MP3 '%s' ensured to be '%d'.", mp3Path, track)
		},
	}

	return cmd
}
