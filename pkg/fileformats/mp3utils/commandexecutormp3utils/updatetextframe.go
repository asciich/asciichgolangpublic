package commandexecutormp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// updateTextFrame ensures the text frame frameId of the MP3 file at path contains the text returned by getNewText.
//
// The tags are read using 'mid3v2 --list' and written using 'mid3v2 --<frameId> <text>'.
// The 'mid3v2' tool (part of the Python package mutagen) must be installed on the machine behind the commandExecutor.
//
// The 'id3v2' tool (id3lib) is deliberately not used: it does not support ID3v2.4 and UTF-8 text frames.
// It would not see the existing values and drop all frames it does not understand.
//
// The getNewText function gets the current text of the frame (empty if there is none) and returns the wanted
// text and whether a change is needed. If no change is needed the file is not touched.
// The label is only used for logging (e.g. 'artist').
func updateTextFrame(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string, frameId string, label string, getNewText func(current string) (string, bool)) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	logging.LogInfoByCtxf(ctx, "Set %s of MP3 '%s' using mid3v2 started.", label, path)

	err := checkMp3FileExists(ctx, commandExecutor, path)
	if err != nil {
		return err
	}

	listOutput, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"mid3v2", "--list", path},
		},
	)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to read the tags of MP3 '%s' using mid3v2: %w", path, err)
	}

	current, _ := genericmp3utils.ParseFrameTextFromMid3v2List(listOutput, frameId)

	wanted, changed := getNewText(current)
	if !changed {
		logging.LogInfoByCtxf(ctx, "The %s of MP3 '%s' is already '%s'.", label, path, current)
		logging.LogInfoByCtxf(ctx, "Set %s of MP3 '%s' using mid3v2 finished.", label, path)
		return nil
	}

	_, err = commandExecutor.RunCommand(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"mid3v2", "--" + frameId, wanted, "--", path},
		},
	)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to set the %s of MP3 '%s' using mid3v2: %w", label, path, err)
	}

	logging.LogChangedByCtxf(ctx, "Set %s of MP3 '%s' to '%s' using mid3v2.", label, path, wanted)
	logging.LogInfoByCtxf(ctx, "Set %s of MP3 '%s' using mid3v2 finished.", label, path)

	return nil
}
