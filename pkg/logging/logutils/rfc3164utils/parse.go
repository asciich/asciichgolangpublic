package rfc3164utils

import (
	"errors"
	"regexp"
	"strconv"

	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/loggeneric"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Returned (wrapped) by Parse if the line is not in RFC3164 format.
var ErrNotRfc3164 = errors.New("log line is not in RFC3164 format")

// <PRI>Mmm dd hh:mm:ss HOSTNAME [TAG[PID]: ]MSG
//
// The day is padded with a space (not a zero) and the timestamp has no year and no timezone.
// The tag is only detected if it is terminated by a colon. Otherwise the whole rest is the message.
var logRegex = regexp.MustCompile(`(?s)^<(?P<priority>\d{1,3})>(?P<timestamp>[A-Z][a-z]{2} [ \d]\d \d{2}:\d{2}:\d{2}) (?P<hostname>\S+) (?:(?P<appname>[^\s:\[\]]{1,32})(?:\[(?P<procid>[^\]]*)\])?: ?)?(?P<msg>.*)$`)

// Parse a log line in RFC3164 format.
//
// If the line is not in RFC3164 format an error wrapping ErrNotRfc3164 is returned.
// Use errors.Is(err, ErrNotRfc3164) to check for it.
func Parse(line string) (*loggeneric.Log, error) {
	if line == "" {
		return nil, tracederrors.TracedErrorEmptyString("line")
	}

	match := logRegex.FindStringSubmatch(line)
	if match == nil {
		return nil, tracederrors.TracedErrorf("%w", ErrNotRfc3164)
	}

	get := func(name string) string {
		return match[logRegex.SubexpIndex(name)]
	}

	priority, err := strconv.Atoi(get("priority"))
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w: parse priority failed: %s", ErrNotRfc3164, err)
	}

	ret := &loggeneric.Log{
		Format:          loggeneric.FormatRfc3164,
		DeviceTimestamp: get("timestamp"),
		Hostname:        get("hostname"),
		AppName:         get("appname"),
		ProcId:          get("procid"),
		Message:         get("msg"),
		Raw:             line,
	}

	err = ret.SetPriority(priority)
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w: %s", ErrNotRfc3164, err)
	}

	return ret, nil
}
