package mp3utils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func ExampleSetArtist() {
	ctx := context.Background()

	// Set the artist of an MP3 file.
	// All other tags and the audio data are preserved.
	// Calling the function again with the same artist does not modify the file.
	mustutils.Must0(mp3utils.SetArtist(ctx, "/path/to/file.mp3", "Some Artist"))

	// No '// Output:' comment since the example needs an MP3 file.
	// The example is compiled but not executed.
}
