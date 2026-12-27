package mp3utils_test

import (
	"bytes"
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_SetTrackNumber(t *testing.T) {
	for _, impl := range getMp3Implementations() {
		t.Run(impl.Name+"_sets track number on file without tags", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			require.NoError(t, impl.SetTrackNumber(ctx, path, 3))

			require.Equal(t, "3", mustReadMp3Tags(t, path).TrackNumber)
		})

		t.Run(impl.Name+"_overwrites existing track number", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			require.NoError(t, impl.SetTrackNumber(ctx, path, 3))
			require.NoError(t, impl.SetTrackNumber(ctx, path, 12))

			require.Equal(t, "12", mustReadMp3Tags(t, path).TrackNumber)
		})

		t.Run(impl.Name+"_second call does not change the file", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			require.NoError(t, impl.SetTrackNumber(ctx, path, 3))

			before, err := os.ReadFile(path)
			require.NoError(t, err)

			require.NoError(t, impl.SetTrackNumber(ctx, path, 3))

			after, err := os.ReadFile(path)
			require.NoError(t, err)

			require.Equal(t, before, after)
		})

		t.Run(impl.Name+"_keeps the total number of tracks", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			writeMp3Tags(t, path, mp3Tags{TrackNumber: "3/10"})

			require.NoError(t, impl.SetTrackNumber(ctx, path, 4))

			require.Equal(t, "4/10", mustReadMp3Tags(t, path).TrackNumber)
		})

		t.Run(impl.Name+"_track number with total already matching is not changed", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			writeMp3Tags(t, path, mp3Tags{TrackNumber: "3/10"})

			before, err := os.ReadFile(path)
			require.NoError(t, err)

			require.NoError(t, impl.SetTrackNumber(ctx, path, 3))

			after, err := os.ReadFile(path)
			require.NoError(t, err)

			require.Equal(t, before, after)
			require.Equal(t, "3/10", mustReadMp3Tags(t, path).TrackNumber)
		})

		t.Run(impl.Name+"_keeps all other tags", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			writeMp3Tags(t, path, mp3Tags{
				Artist:      "Existing Artist",
				Album:       "Existing Album",
				Title:       "Existing Title",
				TrackNumber: "7",
			})

			require.NoError(t, impl.SetTrackNumber(ctx, path, 8))

			require.Equal(t, mp3Tags{
				Artist:      "Existing Artist",
				Album:       "Existing Album",
				Title:       "Existing Title",
				TrackNumber: "8",
			}, mustReadMp3Tags(t, path))
		})

		t.Run(impl.Name+"_keeps the audio data", func(t *testing.T) {
			skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

			ctx := context.Background()
			path := writeTestMp3(t)

			require.NoError(t, impl.SetTrackNumber(ctx, path, 3))

			content, err := os.ReadFile(path)
			require.NoError(t, err)
			require.True(t, bytes.Contains(content, buildMinimalMp3()))
		})
	}
}
