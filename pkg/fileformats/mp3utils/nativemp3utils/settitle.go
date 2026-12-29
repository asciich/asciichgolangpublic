package nativemp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

// SetTitle sets the title (ID3v2 frame 'TIT2') of the MP3 file at path on localhost.
//
// The implementation is native golang. No external tools are required.
// The function is idempotent: if the title is already set the file is not modified.
// All other tags and the audio data are preserved.
//
// The path must end with '.mp3' and the title must not be empty.
// No root privileges are required.
func SetTitle(ctx context.Context, path string, title string) error {
	err := genericmp3utils.CheckSetTextParameters(path, "title", title)
	if err != nil {
		return err
	}

	return updateTextFrame(ctx, path, genericmp3utils.FrameIdTitle, "title", func(current string) (string, bool) {
		return title, current != title
	})
}
