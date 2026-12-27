package nativemp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

// SetArtist sets the artist (ID3v2 frame 'TPE1') of the MP3 file at path on localhost.
//
// The implementation is native golang. No external tools are required.
// The function is idempotent: if the artist is already set the file is not modified.
// All other tags and the audio data are preserved.
//
// The path must end with '.mp3' and the artist must not be empty.
// No root privileges are required.
func SetArtist(ctx context.Context, path string, artist string) error {
	err := genericmp3utils.CheckSetTextParameters(path, "artist", artist)
	if err != nil {
		return err
	}

	return updateTextFrame(ctx, path, genericmp3utils.FrameIdArtist, "artist", func(current string) (string, bool) {
		return artist, current != artist
	})
}
