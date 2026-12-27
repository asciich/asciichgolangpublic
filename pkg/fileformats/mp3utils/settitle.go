package mp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/nativemp3utils"
)

// SetTitle sets the title of the MP3 file at path.
//
// This is a convenience function delegating to [nativemp3utils.SetTitle].
func SetTitle(ctx context.Context, path string, title string) error {
	return nativemp3utils.SetTitle(ctx, path, title)
}
