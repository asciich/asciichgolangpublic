package qrcodeutils

import "time"

// Event contains the data of a calendar event used for event QR codes.
//
// Summary and Start are required. End is optional but must not be before Start if set.
type Event struct {
	Summary     string
	Description string
	Location    string
	Start       time.Time
	End         time.Time
}
