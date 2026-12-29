package genericmp3utils

import (
	"strconv"
	"strings"
)

// Metadata contains the metadata of an MP3 file.
//
// A value which is not set in the MP3 file is represented by its zero value:
// an empty string or 0.
type Metadata struct {
	// The artist (ID3v2 frame 'TPE1').
	Artist string

	// The album (ID3v2 frame 'TALB').
	Album string

	// The title (ID3v2 frame 'TIT2').
	Title string

	// The number of the track (first part of the ID3v2 frame 'TRCK'). 0 if not set.
	TrackNumber int

	// The total number of tracks (second part of the ID3v2 frame 'TRCK'). 0 if not set.
	TotalTracks int
}

// NewMetadata creates the Metadata out of the texts of the ID3v2 frames.
//
// The trackNumberText is the text of the 'TRCK' frame (e.g. '3' or '3/10'). It is split using [ParseTrackNumberText].
//
// It is shared by all implementations so they return the same result.
// The function operates purely on in-memory data and performs no IO.
func NewMetadata(artist string, album string, title string, trackNumberText string) *Metadata {
	trackNumber, totalTracks := ParseTrackNumberText(trackNumberText)

	return &Metadata{
		Artist:      artist,
		Album:       album,
		Title:       title,
		TrackNumber: trackNumber,
		TotalTracks: totalTracks,
	}
}

// ParseTrackNumberText splits the text of a track number frame ('TRCK') into the track number and the total number of tracks.
//
// Examples:
//   - '3' returns 3 and 0.
//   - '3/10' returns 3 and 10.
//   - '' returns 0 and 0.
//
// A part which is empty, not a number or smaller than 1 is returned as 0.
//
// The function operates purely on in-memory data and performs no IO.
func ParseTrackNumberText(text string) (trackNumber int, totalTracks int) {
	position, total, _ := strings.Cut(strings.TrimSpace(text), "/")

	return parsePositiveInt(position), parsePositiveInt(total)
}

// parsePositiveInt returns the number in text or 0 if text is not a number greater than or equal to 1.
func parsePositiveInt(text string) int {
	ret, err := strconv.Atoi(strings.TrimSpace(text))
	if err != nil || ret < 1 {
		return 0
	}

	return ret
}

// FormatAsText returns the metadata as text with one 'key: value' line per value.
//
// A value which is not set is written as 'key:' without a trailing space.
// The lines are always in the same order: artist, album, title, track-number, total-tracks.
// Every line, including the last one, ends with a newline.
//
// The function operates purely on in-memory data and performs no IO.
func (m *Metadata) FormatAsText() string {
	if m == nil {
		return ""
	}

	trackNumber := ""
	if m.TrackNumber > 0 {
		trackNumber = strconv.Itoa(m.TrackNumber)
	}

	totalTracks := ""
	if m.TotalTracks > 0 {
		totalTracks = strconv.Itoa(m.TotalTracks)
	}

	var sb strings.Builder
	sb.WriteString(formatLine("artist", m.Artist))
	sb.WriteString(formatLine("album", m.Album))
	sb.WriteString(formatLine("title", m.Title))
	sb.WriteString(formatLine("track-number", trackNumber))
	sb.WriteString(formatLine("total-tracks", totalTracks))

	return sb.String()
}

func formatLine(key string, value string) string {
	if value == "" {
		return key + ":\n"
	}

	return key + ": " + value + "\n"
}
