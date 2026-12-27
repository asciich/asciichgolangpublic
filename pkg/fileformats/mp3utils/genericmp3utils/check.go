package genericmp3utils

import (
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// CheckMp3Path validates the path of an MP3 file.
//
// The path must not be empty and must end with '.mp3' (case insensitive).
// The suffix check protects other file types from being modified by accident.
//
// The function operates purely on in-memory data and performs no IO.
func CheckMp3Path(path string) error {
	if path == "" {
		return tracederrors.TracedErrorEmptyString("path")
	}

	if !strings.HasSuffix(strings.ToLower(path), ".mp3") {
		return tracederrors.TracedErrorf("path must end with '.mp3' but got '%s'", path)
	}

	return nil
}

// CheckSetTextParameters validates the parameters used to set a text tag (e.g. artist, album or title) of an MP3 file.
//
// The parameterName is the name of the value (e.g. 'artist') and is used in the returned error.
// The value must not be empty.
//
// It is shared by all implementations so they behave the same for invalid input.
// The function operates purely on in-memory data and performs no IO.
func CheckSetTextParameters(path string, parameterName string, value string) error {
	err := CheckMp3Path(path)
	if err != nil {
		return err
	}

	if value == "" {
		return tracederrors.TracedErrorEmptyString(parameterName)
	}

	return nil
}

// CheckSetTrackNumberParameters validates the parameters used to set the track number of an MP3 file.
//
// The track number must be greater than or equal to 1.
//
// It is shared by all implementations so they behave the same for invalid input.
// The function operates purely on in-memory data and performs no IO.
func CheckSetTrackNumberParameters(path string, track int) error {
	err := CheckMp3Path(path)
	if err != nil {
		return err
	}

	if track < 1 {
		return tracederrors.TracedErrorf("track must be greater than or equal to 1 but got '%d'", track)
	}

	return nil
}
