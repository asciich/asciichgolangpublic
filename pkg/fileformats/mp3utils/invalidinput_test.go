package mp3utils_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

// settersWithValidValues returns all setters of the implementation with valid values for everything except the path.
func settersWithValidValues(impl mp3Implementation) map[string]func(ctx context.Context, path string) error {
	return map[string]func(ctx context.Context, path string) error{
		"SetArtist": func(ctx context.Context, path string) error {
			return impl.SetArtist(ctx, path, "Some Artist")
		},
		"SetAlbum": func(ctx context.Context, path string) error {
			return impl.SetAlbum(ctx, path, "Some Album")
		},
		"SetTitle": func(ctx context.Context, path string) error {
			return impl.SetTitle(ctx, path, "Some Title")
		},
		"SetTrackNumber": func(ctx context.Context, path string) error {
			return impl.SetTrackNumber(ctx, path, 1)
		},
	}
}

func Test_Set_InvalidPath(t *testing.T) {
	for _, impl := range getMp3Implementations() {
		for name, call := range settersWithValidValues(impl) {
			t.Run(impl.Name+"_"+name+"_empty path", func(t *testing.T) {
				require.Error(t, call(context.Background(), ""))
			})

			t.Run(impl.Name+"_"+name+"_path without mp3 suffix is not modified", func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "file.txt")
				require.NoError(t, os.WriteFile(path, []byte("plain text"), 0o600))

				require.Error(t, call(context.Background(), path))

				content, err := os.ReadFile(path)
				require.NoError(t, err)
				require.Equal(t, []byte("plain text"), content)
			})

			t.Run(impl.Name+"_"+name+"_not existing file", func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "does-not-exist.mp3")

				require.Error(t, call(context.Background(), path))

				_, err := os.Stat(path)
				require.True(t, os.IsNotExist(err), "The not existing MP3 must not be created.")
			})

			t.Run(impl.Name+"_"+name+"_path is a directory", func(t *testing.T) {
				path := filepath.Join(t.TempDir(), "directory.mp3")
				require.NoError(t, os.Mkdir(path, 0o700))

				require.Error(t, call(context.Background(), path))
			})
		}
	}
}

func Test_Set_InvalidValue(t *testing.T) {
	for _, impl := range getMp3Implementations() {
		t.Run(impl.Name+"_empty artist", func(t *testing.T) {
			require.Error(t, impl.SetArtist(context.Background(), writeTestMp3(t), ""))
		})

		t.Run(impl.Name+"_empty album", func(t *testing.T) {
			require.Error(t, impl.SetAlbum(context.Background(), writeTestMp3(t), ""))
		})

		t.Run(impl.Name+"_empty title", func(t *testing.T) {
			require.Error(t, impl.SetTitle(context.Background(), writeTestMp3(t), ""))
		})

		t.Run(impl.Name+"_track number zero", func(t *testing.T) {
			require.Error(t, impl.SetTrackNumber(context.Background(), writeTestMp3(t), 0))
		})

		t.Run(impl.Name+"_negative track number", func(t *testing.T) {
			require.Error(t, impl.SetTrackNumber(context.Background(), writeTestMp3(t), -1))
		})
	}
}
