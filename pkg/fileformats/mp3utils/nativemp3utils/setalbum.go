package nativemp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

// SetAlbum sets the album (ID3v2 frame 'TALB') of the MP3 file at path on localhost.
//
// The implementation is native golang. No external tools are required.
// The function is idempotent: if the album is already set the file is not modified.
// All other tags and the audio data are preserved.
//
// The path must end with '.mp3' and the album must not be empty.
// No root privileges are required.
func SetAlbum(ctx context.Context, path string, album string) error {
	err := genericmp3utils.CheckSetTextParameters(path, "album", album)
	if err != nil {
		return err
	}

	return updateTextFrame(ctx, path, genericmp3utils.FrameIdAlbum, "album", func(current string) (string, bool) {
		return album, current != album
	})
}
