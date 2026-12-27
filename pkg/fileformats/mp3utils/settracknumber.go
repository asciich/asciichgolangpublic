package mp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/nativemp3utils"
)

// SetTrackNumber sets the track number of the MP3 file at path.
//
// This is a convenience function delegating to [nativemp3utils.SetTrackNumber].
func SetTrackNumber(ctx context.Context, path string, track int) error {
	return nativemp3utils.SetTrackNumber(ctx, path, track)
}
