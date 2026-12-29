package commandexecutormp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

// SetTrackNumber sets the track number (ID3v2 frame 'TRCK') of the MP3 file at path using the commandExecutor.
//
// The implementation uses the 'mid3v2' tool (Python package mutagen) which must be installed on the machine behind the commandExecutor.
// The function is idempotent: if the track number is already set the file is not modified.
// An already existing total number of tracks is preserved (e.g. '3/10' becomes '4/10' for track 4).
//
// The path must end with '.mp3' and the track must be greater than or equal to 1.
// No root privileges are required.
func SetTrackNumber(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string, track int) error {
	err := genericmp3utils.CheckSetTrackNumberParameters(path, track)
	if err != nil {
		return err
	}

	return updateTextFrame(ctx, commandExecutor, path, genericmp3utils.FrameIdTrackNumber, "track number", func(current string) (string, bool) {
		return genericmp3utils.GetNewTrackNumberText(current, track)
	})
}
