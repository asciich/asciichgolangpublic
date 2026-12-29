package genericmp3utils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils/genericmp3utils"
)

func Test_GetNewTrackNumberText(t *testing.T) {
	testCases := []struct {
		name            string
		current         string
		track           int
		expectedText    string
		expectedChanged bool
	}{
		{"no current value", "", 3, "3", true},
		{"same plain number", "3", 3, "3", false},
		{"different plain number", "3", 4, "4", true},
		{"same number with total", "3/10", 3, "3/10", false},
		{"different number with total keeps total", "3/10", 4, "4/10", true},
		{"number with empty total", "3/", 4, "4", true},
		{"not a number", "abc", 4, "4", true},
		{"surrounding whitespace", " 3 ", 3, "3", false},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			text, changed := genericmp3utils.GetNewTrackNumberText(tc.current, tc.track)

			require.Equal(t, tc.expectedText, text)
			require.Equal(t, tc.expectedChanged, changed)
		})
	}
}

func Test_ParseFrameTextFromMid3v2List(t *testing.T) {
	const output = "IDv2 tag info for song.mp3\n" +
		"TALB=Some Album\n" +
		"TIT2=Some Title = with equal sign\n" +
		"TPE1=Some Artist\n" +
		"TRCK=3/10\n"

	t.Run("finds artist", func(t *testing.T) {
		text, found := genericmp3utils.ParseFrameTextFromMid3v2List(output, genericmp3utils.FrameIdArtist)

		require.True(t, found)
		require.Equal(t, "Some Artist", text)
	})

	t.Run("finds track number with total", func(t *testing.T) {
		text, found := genericmp3utils.ParseFrameTextFromMid3v2List(output, genericmp3utils.FrameIdTrackNumber)

		require.True(t, found)
		require.Equal(t, "3/10", text)
	})

	t.Run("keeps equal signs inside the value", func(t *testing.T) {
		text, found := genericmp3utils.ParseFrameTextFromMid3v2List(output, genericmp3utils.FrameIdTitle)

		require.True(t, found)
		require.Equal(t, "Some Title = with equal sign", text)
	})

	t.Run("missing frame", func(t *testing.T) {
		text, found := genericmp3utils.ParseFrameTextFromMid3v2List("IDv2 tag info for song.mp3\nTALB=Some Album\n", genericmp3utils.FrameIdArtist)

		require.False(t, found)
		require.Empty(t, text)
	})

	t.Run("empty output", func(t *testing.T) {
		text, found := genericmp3utils.ParseFrameTextFromMid3v2List("", genericmp3utils.FrameIdArtist)

		require.False(t, found)
		require.Empty(t, text)
	})

	t.Run("windows line endings", func(t *testing.T) {
		text, found := genericmp3utils.ParseFrameTextFromMid3v2List("TPE1=Some Artist\r\nTALB=Some Album\r\n", genericmp3utils.FrameIdArtist)

		require.True(t, found)
		require.Equal(t, "Some Artist", text)
	})
}
