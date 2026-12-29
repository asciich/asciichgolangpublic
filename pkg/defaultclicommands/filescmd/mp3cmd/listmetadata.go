package mp3cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewListMetadataCmd() *cobra.Command {
	const short = "List the metadata (artist, album, title and track number) of an MP3 file."

	cmd := &cobra.Command{
		Use:   "list-metadata <mp3-path>",
		Short: short,
		Long: short + `

The metadata is printed to stdout, one 'key: value' line per value:

    artist: Some Artist
    album: Some Album
    title: Some Title
    track-number: 3
    total-tracks: 10

A value which is not set is printed as 'key:' without a value.
The MP3 file is only read and never modified.

Usage:
    ` + os.Args[0] + ` files mp3 list-metadata <mp3-path>

Usage example:
    ` + os.Args[0] + ` files mp3 list-metadata song.mp3
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 1 {
				logging.LogFatal("Please specify exactly one MP3 file to read.")
			}

			mp3Path := args[0]

			metadata := mustutils.Must(mp3utils.GetMetadata(ctx, mp3Path))

			fmt.Fprint(cmd.OutOrStdout(), metadata.FormatAsText())
		},
	}

	return cmd
}
