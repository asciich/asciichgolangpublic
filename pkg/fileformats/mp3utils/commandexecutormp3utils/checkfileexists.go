package commandexecutormp3utils

import (
	"context"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// checkMp3FileExists returns an error if path is not an existing regular file on the machine behind the commandExecutor.
//
// The existence is evaluated using 'sh' and the output 'yes' or 'no' and not using an exit code.
// This way a failing execution can be distinguished from a not existing file.
// The path is handed over as positional parameter to avoid any shell quoting issues.
func checkMp3FileExists(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	existsOutput, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"sh", "-c", `test -f "$1" && echo yes || echo no`, "sh", path},
		},
	)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to check if MP3 file '%s' exists: %w", path, err)
	}

	switch strings.TrimSpace(existsOutput) {
	case "yes":
		return nil
	case "no":
		return tracederrors.TracedErrorf("MP3 file '%s' does not exist or is not a regular file.", path)
	default:
		return tracederrors.TracedErrorf("Unexpected output '%s' while checking if MP3 file '%s' exists.", existsOutput, path)
	}
}
