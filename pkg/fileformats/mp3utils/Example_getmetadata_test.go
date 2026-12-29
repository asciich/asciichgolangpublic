package mp3utils_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Read the metadata of an MP3 file.
func ExampleGetMetadata() {
	ctx := context.Background()

	// Create a small MP3 to read. In real usage this is your own MP3 file.
	tempDir := mustutils.Must(os.MkdirTemp("", "mp3utils-example"))
	defer os.RemoveAll(tempDir)

	path := filepath.Join(tempDir, "song.mp3")
	mustutils.Must0(os.WriteFile(path, buildMinimalMp3(), 0o600))

	// Set some metadata so there is something to read.
	mustutils.Must0(mp3utils.SetArtist(ctx, path, "Some Artist"))
	mustutils.Must0(mp3utils.SetAlbum(ctx, path, "Some Album"))
	mustutils.Must0(mp3utils.SetTitle(ctx, path, "Some Title"))
	mustutils.Must0(mp3utils.SetTrackNumber(ctx, path, 3))

	// Read the metadata. The file is never modified.
	// A value which is not set is returned as empty string or 0.
	metadata := mustutils.Must(mp3utils.GetMetadata(ctx, path))

	fmt.Println(metadata.Artist)
	fmt.Println(metadata.Album)
	fmt.Println(metadata.Title)
	fmt.Println(metadata.TrackNumber)
	fmt.Println(metadata.TotalTracks)

	// Output:
	// Some Artist
	// Some Album
	// Some Title
	// 3
	// 0
}
