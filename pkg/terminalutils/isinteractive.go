package terminalutils

import (
	"os"

	"golang.org/x/term"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// IsInteractive returns true if the current process is running in an interactive terminal.
//
// A process is considered interactive if its stdin is attached to a terminal (TTY).
// This is NOT the case if stdin is
//   - a pipe (e.g. `echo hello | prog`),
//   - a redirected file (e.g. `prog < file.txt`),
//   - a non terminal character device such as `/dev/null`.
//
// An error is returned if stdin is not available or its state can not be determined
// (e.g. stdin was closed).
//
// This function does not require root privileges.
func IsInteractive() (bool, error) {
	stdin := os.Stdin
	if stdin == nil {
		return false, tracederrors.TracedErrorNil("os.Stdin")
	}

	info, err := stdin.Stat()
	if err != nil {
		return false, tracederrors.TracedErrorf("Unable to stat stdin to check if running in an interactive terminal: %w", err)
	}

	// Pipes and regular files are never a terminal. No need to ask the OS any further.
	if info.Mode()&os.ModeCharDevice == 0 {
		return false, nil
	}

	// Character devices are not necessarily terminals (e.g. /dev/null).
	// Ask the OS if the file descriptor is really a terminal.
	ret := term.IsTerminal(int(stdin.Fd()))

	return ret, nil
}
