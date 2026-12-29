package commandexecutormp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

// SetAlbum sets the album (ID3v2 frame 'TALB') of the MP3 file at path using the commandExecutor.
//
// The implementation uses the 'mid3v2' tool (Python package mutagen) which must be installed on the machine behind the commandExecutor.
// The function is idempotent: if the album is already set the file is not modified.
//
// The path must end with '.mp3' and the album must not be empty.
// No root privileges are required.
func SetAlbum(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string, album string) error {
	err := genericmp3utils.CheckSetTextParameters(path, "album", album)
	if err != nil {
		return err
	}

	return updateTextFrame(ctx, commandExecutor, path, genericmp3utils.FrameIdAlbum, "album", func(current string) (string, bool) {
		return album, current != album
	})
}
