package genericmp3utils

import (
	"strconv"
	"strings"
)

// The ID3v2 frame IDs used to store the metadata.
const (
	FrameIdArtist      = "TPE1"
	FrameIdAlbum       = "TALB"
	FrameIdTitle       = "TIT2"
	FrameIdTrackNumber = "TRCK"
)

// GetNewTrackNumberText returns the text the track number frame ('TRCK') must contain to represent track.
//
// The current text may be empty (no frame), a plain number (e.g. '3') or a number with total (e.g. '3/10').
// An already existing total is preserved: current '3/10' and track 4 returns '4/10'.
//
// The returned bool is false if the current text already represents track. Then no change is needed
// and the current text is returned unchanged.
//
// The function operates purely on in-memory data and performs no IO.
func GetNewTrackNumberText(current string, track int) (string, bool) {
	wanted := strconv.Itoa(track)

	current = strings.TrimSpace(current)
	if current == "" {
		return wanted, true
	}

	position, total, hasTotal := strings.Cut(current, "/")

	currentTrack, err := strconv.Atoi(strings.TrimSpace(position))
	if err == nil && currentTrack == track {
		return current, false
	}

	total = strings.TrimSpace(total)
	if hasTotal && total != "" {
		return wanted + "/" + total, true
	}

	return wanted, true
}

// ParseFrameTextFromMid3v2List extracts the text of the frame frameId from the output of 'mid3v2 --list <file>'.
//
// A line of the output looks like this: 'TPE1=Some Artist'.
//
// The returned bool is false if the output contains no such frame. In this case the returned text is empty.
//
// The function operates purely on in-memory data and performs no IO.
func ParseFrameTextFromMid3v2List(output string, frameId string) (string, bool) {
	prefix := frameId + "="

	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimRight(line, "\r")

		value, found := strings.CutPrefix(line, prefix)
		if found {
			return value, true
		}
	}

	return "", false
}
