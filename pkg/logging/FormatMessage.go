package logging

import "fmt"

// formatMessage formats the message with the given arguments.
//
// If no arguments are given the message is returned unchanged and is NOT interpreted as format string.
// This way a message containing a '%' is not garbled (e.g. "%!(NOVERB)").
func formatMessage(logmessage string, args ...interface{}) string {
	if len(args) == 0 {
		return logmessage
	}

	return fmt.Sprintf(logmessage, args...)
}
