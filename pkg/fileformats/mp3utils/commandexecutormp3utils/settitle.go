package commandexecutormp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

// SetTitle sets the title (ID3v2 frame 'TIT2') of the MP3 file at path using the commandExecutor.
//
// The implementation uses the 'mid3v2' tool (Python package mutagen) which must be installed on the machine behind the commandExecutor.
// The function is idempotent: if the title is already set the file is not modified.
//
// The path must end with '.mp3' and the title must not be empty.
// No root privileges are required.
func SetTitle(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string, title string) error {
	err := genericmp3utils.CheckSetTextParameters(path, "title", title)
	if err != nil {
		return err
	}

	return updateTextFrame(ctx, commandExecutor, path, genericmp3utils.FrameIdTitle, "title", func(current string) (string, bool) {
		return title, current != title
	})
}
