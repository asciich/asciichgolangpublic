package commandexecutormp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

// SetArtist sets the artist (ID3v2 frame 'TPE1') of the MP3 file at path using the commandExecutor.
//
// The implementation uses the 'mid3v2' tool (Python package mutagen) which must be installed on the machine behind the commandExecutor.
// The function is idempotent: if the artist is already set the file is not modified.
//
// The path must end with '.mp3' and the artist must not be empty.
// No root privileges are required.
func SetArtist(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string, artist string) error {
	err := genericmp3utils.CheckSetTextParameters(path, "artist", artist)
	if err != nil {
		return err
	}

	return updateTextFrame(ctx, commandExecutor, path, genericmp3utils.FrameIdArtist, "artist", func(current string) (string, bool) {
		return artist, current != artist
	})
}
