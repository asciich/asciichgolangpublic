package nativemp3utils

import (
	"context"
	"os"

	"github.com/bogem/id3v2/v2"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// updateTextFrame ensures the text frame frameId of the MP3 file at path contains the text returned by getNewText.
//
// The getNewText function gets the current text of the frame (empty if there is none) and returns the wanted
// text and whether a change is needed. If no change is needed the file is not touched.
// The label is only used for logging (e.g. 'artist').
func updateTextFrame(ctx context.Context, path string, frameId string, label string, getNewText func(current string) (string, bool)) (err error) {
	info, statErr := os.Stat(path)
	if statErr != nil {
		return tracederrors.TracedErrorf("Unable to access MP3 file '%s': %w", path, statErr)
	}

	if !info.Mode().IsRegular() {
		return tracederrors.TracedErrorf("MP3 path '%s' is not a regular file.", path)
	}

	logging.LogInfoByCtxf(ctx, "Set %s of MP3 '%s' started.", label, path)

	tag, openErr := id3v2.Open(path, id3v2.Options{Parse: true})
	if openErr != nil {
		return tracederrors.TracedErrorf("Unable to open the tags of MP3 '%s': %w", path, openErr)
	}

	defer func() {
		closeErr := tag.Close()
		if err == nil && closeErr != nil {
			err = tracederrors.TracedErrorf("Unable to close MP3 '%s': %w", path, closeErr)
		}
	}()

	current := tag.GetTextFrame(frameId).Text

	wanted, changed := getNewText(current)
	if !changed {
		logging.LogInfoByCtxf(ctx, "The %s of MP3 '%s' is already '%s'.", label, path, current)
		logging.LogInfoByCtxf(ctx, "Set %s of MP3 '%s' finished.", label, path)
		return nil
	}

	tag.AddTextFrame(frameId, tag.DefaultEncoding(), wanted)

	saveErr := tag.Save()
	if saveErr != nil {
		return tracederrors.TracedErrorf("Unable to save the %s of MP3 '%s': %w", label, path, saveErr)
	}

	logging.LogChangedByCtxf(ctx, "Set %s of MP3 '%s' to '%s'.", label, path, wanted)
	logging.LogInfoByCtxf(ctx, "Set %s of MP3 '%s' finished.", label, path)

	return nil
}
