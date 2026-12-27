package mp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/nativemp3utils"
)

// SetArtist sets the artist of the MP3 file at path.
//
// This is a convenience function delegating to [nativemp3utils.SetArtist].
func SetArtist(ctx context.Context, path string, artist string) error {
	return nativemp3utils.SetArtist(ctx, path, artist)
}
