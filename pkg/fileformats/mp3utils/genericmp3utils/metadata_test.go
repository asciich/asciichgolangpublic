package genericmp3utils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

func Test_ParseTrackNumberText(t *testing.T) {
	testCases := []struct {
		name          string
		text          string
		expectedTrack int
		expectedTotal int
	}{
		{"empty", "", 0, 0},
		{"plain number", "3", 3, 0},
		{"number with total", "3/10", 3, 10},
		{"whitespace", " 3 / 10 ", 3, 10},
		{"not a number", "abc", 0, 0},
		{"total is not a number", "3/abc", 3, 0},
		{"empty position", "/10", 0, 10},
		{"empty total", "3/", 3, 0},
		{"zero", "0", 0, 0},
		{"negative position", "-1/5", 0, 5},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			track, total := genericmp3utils.ParseTrackNumberText(tc.text)

			require.Equal(t, tc.expectedTrack, track)
			require.Equal(t, tc.expectedTotal, total)
		})
	}
}

func Test_NewMetadata(t *testing.T) {
	t.Run("all values", func(t *testing.T) {
		metadata := genericmp3utils.NewMetadata("Some Artist", "Some Album", "Some Title", "3/10")

		require.Equal(t, &genericmp3utils.Metadata{
			Artist:      "Some Artist",
			Album:       "Some Album",
			Title:       "Some Title",
			TrackNumber: 3,
			TotalTracks: 10,
		}, metadata)
	})

	t.Run("no values", func(t *testing.T) {
		require.Equal(t, &genericmp3utils.Metadata{}, genericmp3utils.NewMetadata("", "", "", ""))
	})
}

func Test_Metadata_FormatAsText(t *testing.T) {
	t.Run("all values", func(t *testing.T) {
		metadata := &genericmp3utils.Metadata{
			Artist:      "Some Artist",
			Album:       "Some Album",
			Title:       "Some Title",
			TrackNumber: 3,
			TotalTracks: 10,
		}

		require.Equal(
			t,
			"artist: Some Artist\n"+
				"album: Some Album\n"+
				"title: Some Title\n"+
				"track-number: 3\n"+
				"total-tracks: 10\n",
			metadata.FormatAsText(),
		)
	})

	t.Run("track number without total", func(t *testing.T) {
		metadata := &genericmp3utils.Metadata{Artist: "Some Artist", TrackNumber: 3}

		require.Equal(
			t,
			"artist: Some Artist\n"+
				"album:\n"+
				"title:\n"+
				"track-number: 3\n"+
				"total-tracks:\n",
			metadata.FormatAsText(),
		)
	})

	t.Run("no values", func(t *testing.T) {
		require.Equal(
			t,
			"artist:\nalbum:\ntitle:\ntrack-number:\ntotal-tracks:\n",
			(&genericmp3utils.Metadata{}).FormatAsText(),
		)
	})

	t.Run("nil metadata", func(t *testing.T) {
		var metadata *genericmp3utils.Metadata

		require.Empty(t, metadata.FormatAsText())
	})
}
