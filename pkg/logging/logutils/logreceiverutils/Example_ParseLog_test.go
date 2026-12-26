package logreceiverutils_test

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/logreceiverutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// ParseLog detects the format (RFC5424 or RFC3164) automatically.
// A line in an unknown format is not lost: it is returned with the format "unknown".
func ExampleParseLog() {
	// A line in RFC5424 format:
	rfc5424 := mustutils.Must(logreceiverutils.ParseLog(
		"<14>1 2026-12-25T23:20:01+01:00 ds-muehlacker Connection 4321 - - User logged in.",
	))
	fmt.Println(rfc5424.Format, rfc5424.Hostname, rfc5424.AppName, rfc5424.Message)

	// A line in RFC3164 format:
	rfc3164 := mustutils.Must(logreceiverutils.ParseLog(
		"<13>Dec 25 23:20:02 ds-muehlacker sshd[12]: Accepted password for admin",
	))
	fmt.Println(rfc3164.Format, rfc3164.Hostname, rfc3164.AppName, rfc3164.Message)

	// Anything else:
	unknown := mustutils.Must(logreceiverutils.ParseLog("hello world"))
	fmt.Println(unknown.Format, unknown.Message)

	// Output:
	// rfc5424 ds-muehlacker Connection User logged in.
	// rfc3164 ds-muehlacker sshd Accepted password for admin
	// unknown hello world
}
