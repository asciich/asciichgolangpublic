package mp3utils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/nativemp3utils"
)

// Metadata contains the metadata of an MP3 file.
//
// This is an alias of [genericmp3utils.Metadata] so callers only need to import mp3utils.
type Metadata = genericmp3utils.Metadata

// GetMetadata reads the metadata (artist, album, title and track number) of the MP3 file at path.
//
// This is a convenience function delegating to [nativemp3utils.GetMetadata].
func GetMetadata(ctx context.Context, path string) (*Metadata, error) {
	return nativemp3utils.GetMetadata(ctx, path)
}
