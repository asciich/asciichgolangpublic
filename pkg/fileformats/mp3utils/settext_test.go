package mp3utils_test

import (
	"bytes"
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// textSetter describes one of the text tag setters (artist, album, title).
type textSetter struct {
	Name  string
	Set   func(impl mp3Implementation) func(ctx context.Context, path string, value string) error
	Field func(tags *mp3Tags) *string
}

func getTextSetters() []textSetter {
	return []textSetter{
		{
			Name:  "artist",
			Set:   func(impl mp3Implementation) func(ctx context.Context, path string, value string) error { return impl.SetArtist },
			Field: func(tags *mp3Tags) *string { return &tags.Artist },
		},
		{
			Name:  "album",
			Set:   func(impl mp3Implementation) func(ctx context.Context, path string, value string) error { return impl.SetAlbum },
			Field: func(tags *mp3Tags) *string { return &tags.Album },
		},
		{
			Name:  "title",
			Set:   func(impl mp3Implementation) func(ctx context.Context, path string, value string) error { return impl.SetTitle },
			Field: func(tags *mp3Tags) *string { return &tags.Title },
		},
	}
}

func Test_SetTextTags(t *testing.T) {
	for _, impl := range getMp3Implementations() {
		for _, setter := range getTextSetters() {
			set := setter.Set(impl)
			prefix := impl.Name + "_" + setter.Name

			t.Run(prefix+"_sets value on file without tags", func(t *testing.T) {
				skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

				ctx := context.Background()
				path := writeTestMp3(t)

				require.NoError(t, set(ctx, path, "Some Value"))

				tags := mustReadMp3Tags(t, path)
				require.Equal(t, "Some Value", *setter.Field(&tags))
			})

			t.Run(prefix+"_overwrites existing value", func(t *testing.T) {
				skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

				ctx := context.Background()
				path := writeTestMp3(t)

				require.NoError(t, set(ctx, path, "First Value"))
				require.NoError(t, set(ctx, path, "Second Value"))

				tags := mustReadMp3Tags(t, path)
				require.Equal(t, "Second Value", *setter.Field(&tags))
			})

			t.Run(prefix+"_second call does not change the file", func(t *testing.T) {
				skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

				ctx := context.Background()
				path := writeTestMp3(t)

				require.NoError(t, set(ctx, path, "Some Value"))

				before, err := os.ReadFile(path)
				require.NoError(t, err)

				require.NoError(t, set(ctx, path, "Some Value"))

				after, err := os.ReadFile(path)
				require.NoError(t, err)

				require.Equal(t, before, after)
			})

			t.Run(prefix+"_keeps all other tags", func(t *testing.T) {
				skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

				ctx := context.Background()
				path := writeTestMp3(t)

				writeMp3Tags(t, path, mp3Tags{
					Artist:      "Existing Artist",
					Album:       "Existing Album",
					Title:       "Existing Title",
					TrackNumber: "7",
				})

				expected := mustReadMp3Tags(t, path)
				*setter.Field(&expected) = "New Value"

				require.NoError(t, set(ctx, path, "New Value"))

				require.Equal(t, expected, mustReadMp3Tags(t, path))
			})

			t.Run(prefix+"_keeps the audio data", func(t *testing.T) {
				skipInGithubCiIfMid3v2Required(t, impl.RequiresMid3v2)

				ctx := context.Background()
				path := writeTestMp3(t)

				require.NoError(t, set(ctx, path, "Some Value"))

				content, err := os.ReadFile(path)
				require.NoError(t, err)
				require.True(t, bytes.Contains(content, buildMinimalMp3()))
			})
		}
	}
}
