package commandexecutormp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// GetMetadata reads the metadata (artist, album, title and track number) of the MP3 file at path using the commandExecutor.
//
// The implementation uses the 'mid3v2' tool (Python package mutagen) which must be installed on the machine behind the commandExecutor.
// The file is only read and never modified.
//
// An MP3 file without tags returns empty metadata and no error.
// The path must end with '.mp3' and must be an existing regular file.
// No root privileges are required.
func GetMetadata(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string) (*genericmp3utils.Metadata, error) {
	if commandExecutor == nil {
		return nil, tracederrors.TracedErrorNil("commandExecutor")
	}

	err := genericmp3utils.CheckMp3Path(path)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Get metadata of MP3 '%s' using mid3v2 started.", path)

	err = checkMp3FileExists(ctx, commandExecutor, path)
	if err != nil {
		return nil, err
	}

	listOutput, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"mid3v2", "--list", path},
		},
	)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to read the tags of MP3 '%s' using mid3v2: %w", path, err)
	}

	artist, _ := genericmp3utils.ParseFrameTextFromMid3v2List(listOutput, genericmp3utils.FrameIdArtist)
	album, _ := genericmp3utils.ParseFrameTextFromMid3v2List(listOutput, genericmp3utils.FrameIdAlbum)
	title, _ := genericmp3utils.ParseFrameTextFromMid3v2List(listOutput, genericmp3utils.FrameIdTitle)
	trackNumberText, _ := genericmp3utils.ParseFrameTextFromMid3v2List(listOutput, genericmp3utils.FrameIdTrackNumber)

	ret := genericmp3utils.NewMetadata(artist, album, title, trackNumberText)

	logging.LogInfoByCtxf(ctx, "Get metadata of MP3 '%s' using mid3v2 finished.", path)

	return ret, nil
}
