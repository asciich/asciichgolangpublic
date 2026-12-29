package mp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/nativemp3utils"
)

// SetAlbum sets the album of the MP3 file at path.
//
// This is a convenience function delegating to [nativemp3utils.SetAlbum].
func SetAlbum(ctx context.Context, path string, album string) error {
	return nativemp3utils.SetAlbum(ctx, path, album)
}
