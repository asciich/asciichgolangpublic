package mp3utils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func ExampleSetTrackNumber() {
	ctx := context.Background()

	// Set the track number of an MP3 file.
	// An already existing total number of tracks (e.g. '3/10') is preserved.
	// All other tags and the audio data are preserved.
	// Calling the function again with the same track number does not modify the file.
	mustutils.Must0(mp3utils.SetTrackNumber(ctx, "/path/to/file.mp3", 3))

	// No '// Output:' comment since the example needs an MP3 file.
	// The example is compiled but not executed.
}
