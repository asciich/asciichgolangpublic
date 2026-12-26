package logreceiverutils

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/loggeneric"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/rfc3164utils"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/rfc5424utils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

var priorityRegex = regexp.MustCompile(`^<(\d{1,3})>`)

// Parses a log line and detects the format automatically.
//
// The following formats are tried in this order:
//   - RFC5424 (see rfc5424utils)
//   - RFC3164 (see rfc3164utils)
//
// A line which matches none of them is NOT an error. It is returned with the format
// loggeneric.FormatUnknown so no received log is lost. If the line starts with a syslog
// priority it is decoded and removed from the message.
//
// Trailing line breaks and NUL characters are removed. An empty line is an error.
func ParseLog(line string) (*loggeneric.Log, error) {
	line = strings.TrimRight(line, "\r\n\x00")
	if line == "" {
		return nil, tracederrors.TracedErrorEmptyString("line")
	}

	parsed, err := rfc5424utils.Parse(line)
	if err == nil {
		return parsed, nil
	}

	if !errors.Is(err, rfc5424utils.ErrNotRfc5424) {
		return nil, err
	}

	parsed, err = rfc3164utils.Parse(line)
	if err == nil {
		return parsed, nil
	}

	if !errors.Is(err, rfc3164utils.ErrNotRfc3164) {
		return nil, err
	}

	return newUnknownLog(line), nil
}

func newUnknownLog(line string) *loggeneric.Log {
	ret := &loggeneric.Log{
		Format:  loggeneric.FormatUnknown,
		Message: line,
		Raw:     line,
	}

	match := priorityRegex.FindStringSubmatch(line)
	if match == nil {
		return ret
	}

	priority, err := strconv.Atoi(match[1])
	if err != nil {
		return ret // Can not happen since the regex only matches digits. The log is kept unparsed.
	}

	err = ret.SetPriority(priority)
	if err != nil {
		return ret // Priority out of range: this is not a syslog priority. The log is kept unparsed.
	}

	ret.Message = line[len(match[0]):]

	return ret
}
