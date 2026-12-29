package mp3cmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewMp3Cmd() *cobra.Command {
	const short = "Work with MP3 files."

	cmd := &cobra.Command{
		Use:   "mp3",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` files mp3 <list-metadata|set-album|set-artist|set-title|set-track-number> [flags]
`,
	}

	cmd.AddCommand(
		NewListMetadataCmd(),
		NewSetAlbumCmd(),
		NewSetArtistCmd(),
		NewSetTitleCmd(),
		NewSetTrackNumberCmd(),
	)

	return cmd
}
