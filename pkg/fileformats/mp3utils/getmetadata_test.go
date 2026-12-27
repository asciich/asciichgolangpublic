package mp3utils_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/commandexecutormp3utils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/nativemp3utils"
)

type getMetadataImplementation struct {
	Name        string
	GetMetadata func(ctx context.Context, path string) (*mp3utils.Metadata, error)

	// RequiresMid3v2 is true if the implementation uses the 'mid3v2' tool.
	// The tests of such an implementation are skipped in the Github CI.
	RequiresMid3v2 bool
}

// getGetMetadataImplementations returns all implementations of GetMetadata.
// The commandexecutor implementations require the 'mid3v2' tool (Python package mutagen) to be installed.
func getGetMetadataImplementations() []getMetadataImplementation {
	return []getMetadataImplementation{
		{
			Name:        "mp3utils",
			GetMetadata: mp3utils.GetMetadata,
		},
		{
			Name:        "nativemp3utils",
			GetMetadata: nativemp3utils.GetMetadata,
		},
		{
			Name: "commandexecutormp3utils_bash",
			GetMetadata: func(ctx context.Context, path string) (*mp3utils.Metadata, error) {
				return commandexecutormp3utils.GetMetadata(ctx, commandexecutorbashoo.Bash(), path)
			},
			RequiresMid3v2: true,
		},
		{
			Name: "commandexecutormp3utils_exec",
			GetMetadata: func(ctx context.Context, path string) (*mp3utils.Metadata, error) {
				return commandexecutormp3utils.GetMetadata(ctx, commandexecutorexecoo.Exec(), path)
			},
			RequiresMid3v2: true,
		},
	}
}

func Test_GetMetadata(t *testing.T) {
	for _, impl := range getGetMetadataImplementations() {
		t.Run(impl.Name+"_file without tags returns empty metadata", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			path := writeTestMp3(t)

			metadata, err := impl.GetMetadata(context.Background(), path)
			require.NoError(t, err)
			require.Equal(t, &mp3utils.Metadata{}, metadata)
		})

		t.Run(impl.Name+"_returns all tags", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			path := writeTestMp3(t)
			writeMp3Tags(t, path, mp3Tags{
				Artist:      "Some Artist",
				Album:       "Some Album",
				Title:       "Some Title",
				TrackNumber: "3/10",
			})

			metadata, err := impl.GetMetadata(context.Background(), path)
			require.NoError(t, err)
			require.Equal(t, &mp3utils.Metadata{
				Artist:      "Some Artist",
				Album:       "Some Album",
				Title:       "Some Title",
				TrackNumber: 3,
				TotalTracks: 10,
			}, metadata)
		})

		t.Run(impl.Name+"_track number without total", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			path := writeTestMp3(t)
			writeMp3Tags(t, path, mp3Tags{
				Artist:      "Some Artist",
				Album:       "Some Album",
				Title:       "Some Title",
				TrackNumber: "7",
			})

			metadata, err := impl.GetMetadata(context.Background(), path)
			require.NoError(t, err)
			require.Equal(t, 7, metadata.TrackNumber)
			require.Equal(t, 0, metadata.TotalTracks)
		})

		t.Run(impl.Name+"_returns the values written by the setters", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			require.NoError(t, mp3utils.SetArtist(ctx, path, "Some Artist"))
			require.NoError(t, mp3utils.SetAlbum(ctx, path, "Some Album"))
			require.NoError(t, mp3utils.SetTitle(ctx, path, "Some Title"))
			require.NoError(t, mp3utils.SetTrackNumber(ctx, path, 5))

			metadata, err := impl.GetMetadata(ctx, path)
			require.NoError(t, err)
			require.Equal(t, &mp3utils.Metadata{
				Artist:      "Some Artist",
				Album:       "Some Album",
				Title:       "Some Title",
				TrackNumber: 5,
			}, metadata)
		})

		t.Run(impl.Name+"_does not modify the file", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			path := writeTestMp3(t)
			writeMp3Tags(t, path, mp3Tags{
				Artist:      "Some Artist",
				Album:       "Some Album",
				Title:       "Some Title",
				TrackNumber: "3/10",
			})

			before, err := os.ReadFile(path)
			require.NoError(t, err)

			_, err = impl.GetMetadata(context.Background(), path)
			require.NoError(t, err)

			after, err := os.ReadFile(path)
			require.NoError(t, err)

			require.Equal(t, before, after)
		})

		t.Run(impl.Name+"_file without tags is not modified", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			path := writeTestMp3(t)

			before, err := os.ReadFile(path)
			require.NoError(t, err)

			_, err = impl.GetMetadata(context.Background(), path)
			require.NoError(t, err)

			after, err := os.ReadFile(path)
			require.NoError(t, err)

			require.Equal(t, before, after)
		})
	}
}

// Test_GetMetadata_InvalidInput does not need the 'mid3v2' tool:
// the invalid input is rejected by the parameter and file existence checks before the tool is called.
func Test_GetMetadata_InvalidInput(t *testing.T) {
	for _, impl := range getGetMetadataImplementations() {
		t.Run(impl.Name+"_empty path", func(t *testing.T) {
			metadata, err := impl.GetMetadata(context.Background(), "")
			require.Error(t, err)
			require.Nil(t, metadata)
		})

		t.Run(impl.Name+"_path without mp3 suffix", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "file.txt")
			require.NoError(t, os.WriteFile(path, []byte("plain text"), 0o600))

			metadata, err := impl.GetMetadata(context.Background(), path)
			require.Error(t, err)
			require.Nil(t, metadata)
		})

		t.Run(impl.Name+"_not existing file", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "does-not-exist.mp3")

			metadata, err := impl.GetMetadata(context.Background(), path)
			require.Error(t, err)
			require.Nil(t, metadata)

			_, statErr := os.Stat(path)
			require.True(t, os.IsNotExist(statErr), "The not existing MP3 must not be created.")
		})

		t.Run(impl.Name+"_path is a directory", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "directory.mp3")
			require.NoError(t, os.Mkdir(path, 0o700))

			metadata, err := impl.GetMetadata(context.Background(), path)
			require.Error(t, err)
			require.Nil(t, metadata)
		})
	}
}
