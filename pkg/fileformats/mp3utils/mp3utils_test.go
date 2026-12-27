package mp3utils_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/bogem/id3v2/v2"
	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/continuousintegration"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/commandexecutormp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/nativemp3utils"
)

type mp3Implementation struct {
	Name           string
	SetArtist      func(ctx context.Context, path string, artist string) error
	SetAlbum       func(ctx context.Context, path string, album string) error
	SetTitle       func(ctx context.Context, path string, title string) error
	SetTrackNumber func(ctx context.Context, path string, track int) error

	// RequiresMid3v2 is true if the implementation uses the 'mid3v2' tool.
	// The tests of such an implementation are skipped in the Github CI.
	RequiresMid3v2 bool
}

// getMp3Implementations returns all implementations of the MP3 functions.
// The commandexecutor implementations require the 'mid3v2' tool (Python package mutagen) to be installed.
func getMp3Implementations() []mp3Implementation {
	return []mp3Implementation{
		{
			Name:           "mp3utils",
			SetArtist:      mp3utils.SetArtist,
			SetAlbum:       mp3utils.SetAlbum,
			SetTitle:       mp3utils.SetTitle,
			SetTrackNumber: mp3utils.SetTrackNumber,
		},
		{
			Name:           "nativemp3utils",
			SetArtist:      nativemp3utils.SetArtist,
			SetAlbum:       nativemp3utils.SetAlbum,
			SetTitle:       nativemp3utils.SetTitle,
			SetTrackNumber: nativemp3utils.SetTrackNumber,
		},
		{
			Name: "commandexecutormp3utils_bash",
			SetArtist: func(ctx context.Context, path string, artist string) error {
				return commandexecutormp3utils.SetArtist(ctx, commandexecutorbashoo.Bash(), path, artist)
			},
			SetAlbum: func(ctx context.Context, path string, album string) error {
				return commandexecutormp3utils.SetAlbum(ctx, commandexecutorbashoo.Bash(), path, album)
			},
			SetTitle: func(ctx context.Context, path string, title string) error {
				return commandexecutormp3utils.SetTitle(ctx, commandexecutorbashoo.Bash(), path, title)
			},
			SetTrackNumber: func(ctx context.Context, path string, track int) error {
				return commandexecutormp3utils.SetTrackNumber(ctx, commandexecutorbashoo.Bash(), path, track)
			},
			RequiresMid3v2: true,
		},
		{
			Name: "commandexecutormp3utils_exec",
			SetArtist: func(ctx context.Context, path string, artist string) error {
				return commandexecutormp3utils.SetArtist(ctx, commandexecutorexecoo.Exec(), path, artist)
			},
			SetAlbum: func(ctx context.Context, path string, album string) error {
				return commandexecutormp3utils.SetAlbum(ctx, commandexecutorexecoo.Exec(), path, album)
			},
			SetTitle: func(ctx context.Context, path string, title string) error {
				return commandexecutormp3utils.SetTitle(ctx, commandexecutorexecoo.Exec(), path, title)
			},
			SetTrackNumber: func(ctx context.Context, path string, track int) error {
				return commandexecutormp3utils.SetTrackNumber(ctx, commandexecutorexecoo.Exec(), path, track)
			},
			RequiresMid3v2: true,
		},
	}
}

// skipInGithubCiIfMid3v2Required skips the test in the Github CI if the test uses the 'mid3v2' tool.
func skipInGithubCiIfMid3v2Required(t *testing.T, requiresMid3v2 bool) {
	t.Helper()

	if requiresMid3v2 {
		continuousintegration.SkipInGithubCi(t, "Skipped in Github CI: requires the 'mid3v2' tool (Python package mutagen).")
	}
}

// mp3Tags contains the tags validated by the tests.
type mp3Tags struct {
	Artist      string
	Album       string
	Title       string
	TrackNumber string
}

// buildMinimalMp3 returns the audio data of a minimal MP3: three silent MPEG-1 Layer 3 frames (128 kbit/s, 44.1 kHz).
func buildMinimalMp3() []byte {
	frame := make([]byte, 417)
	copy(frame, []byte{0xFF, 0xFB, 0x90, 0x00})

	ret := []byte{}
	for range 3 {
		ret = append(ret, frame...)
	}

	return ret
}

// writeTestMp3 writes a minimal MP3 without any tags into a temporary directory and returns its path.
func writeTestMp3(t *testing.T) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "test.mp3")
	require.NoError(t, os.WriteFile(path, buildMinimalMp3(), 0o600))

	return path
}

// readMp3Tags reads the tags of the MP3 at path directly using the id3v2 library.
func readMp3Tags(path string) (mp3Tags, error) {
	tag, err := id3v2.Open(path, id3v2.Options{Parse: true})
	if err != nil {
		return mp3Tags{}, err
	}
	defer tag.Close()

	return mp3Tags{
		Artist:      tag.Artist(),
		Album:       tag.Album(),
		Title:       tag.Title(),
		TrackNumber: tag.GetTextFrame("TRCK").Text,
	}, nil
}

func mustReadMp3Tags(t *testing.T, path string) mp3Tags {
	t.Helper()

	ret, err := readMp3Tags(path)
	require.NoError(t, err)

	return ret
}

// writeMp3Tags writes all tags to the MP3 at path directly using the id3v2 library.
func writeMp3Tags(t *testing.T, path string, tags mp3Tags) {
	t.Helper()

	tag, err := id3v2.Open(path, id3v2.Options{Parse: true})
	require.NoError(t, err)

	tag.SetArtist(tags.Artist)
	tag.SetAlbum(tags.Album)
	tag.SetTitle(tags.Title)
	tag.AddTextFrame("TRCK", tag.DefaultEncoding(), tags.TrackNumber)

	require.NoError(t, tag.Save())
	require.NoError(t, tag.Close())
}
