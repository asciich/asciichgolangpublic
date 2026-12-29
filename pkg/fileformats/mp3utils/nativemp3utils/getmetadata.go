package nativemp3utils

import (
	"context"
	"os"

	"github.com/bogem/id3v2/v2"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// GetMetadata reads the metadata (artist, album, title and track number) of the MP3 file at path on localhost.
//
// The implementation is native golang. No external tools are required.
// The file is opened read-only and never modified.
//
// An MP3 file without tags returns empty metadata and no error.
// The path must end with '.mp3' and must be an existing regular file.
// No root privileges are required.
func GetMetadata(ctx context.Context, path string) (*genericmp3utils.Metadata, error) {
	err := genericmp3utils.CheckMp3Path(path)
	if err != nil {
		return nil, err
	}

	info, statErr := os.Stat(path)
	if statErr != nil {
		return nil, tracederrors.TracedErrorf("Unable to access MP3 file '%s': %w", path, statErr)
	}

	if !info.Mode().IsRegular() {
		return nil, tracederrors.TracedErrorf("MP3 path '%s' is not a regular file.", path)
	}

	logging.LogInfoByCtxf(ctx, "Get metadata of MP3 '%s' started.", path)

	file, openErr := os.Open(path)
	if openErr != nil {
		return nil, tracederrors.TracedErrorf("Unable to open MP3 file '%s': %w", path, openErr)
	}
	defer file.Close()

	tag, parseErr := id3v2.ParseReader(file, id3v2.Options{Parse: true})
	if parseErr != nil {
		return nil, tracederrors.TracedErrorf("Unable to read the tags of MP3 '%s': %w", path, parseErr)
	}

	ret := genericmp3utils.NewMetadata(
		tag.GetTextFrame(genericmp3utils.FrameIdArtist).Text,
		tag.GetTextFrame(genericmp3utils.FrameIdAlbum).Text,
		tag.GetTextFrame(genericmp3utils.FrameIdTitle).Text,
		tag.GetTextFrame(genericmp3utils.FrameIdTrackNumber).Text,
	)

	logging.LogInfoByCtxf(ctx, "Get metadata of MP3 '%s' finished.", path)

	return ret, nil
}
