package rfc5424utils

import (
	"errors"
	"regexp"
	"strconv"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/loggeneric"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Returned (wrapped) by Parse if the line is not in RFC5424 format.
var ErrNotRfc5424 = errors.New("log line is not in RFC5424 format")

// <PRI>VERSION TIMESTAMP HOSTNAME APP-NAME PROCID MSGID STRUCTURED-DATA [MSG]
var logRegex = regexp.MustCompile(`(?s)^<(?P<priority>\d{1,3})>(?P<version>[1-9]\d{0,2}) (?P<timestamp>\S+) (?P<hostname>\S+) (?P<appname>\S+) (?P<procid>\S+) (?P<msgid>\S+) (?P<sd>-|(?:\[(?:[^\]\\]|\\.)*\])+)(?: (?P<msg>.*))?$`)

var (
	sdElementRegex   = regexp.MustCompile(`\[([^\s\]=]+)((?:\s+[^\s=\]"]+="(?:[^"\\]|\\.)*")*)\]`)
	sdParamRegex     = regexp.MustCompile(`([^\s=\]"]+)="((?:[^"\\]|\\.)*)"`)
	sdValueUnescaper = strings.NewReplacer(`\"`, `"`, `\\`, `\`, `\]`, `]`)
)

// Parse a log line in RFC5424 format.
//
// If the line is not in RFC5424 format an error wrapping ErrNotRfc5424 is returned.
// Use errors.Is(err, ErrNotRfc5424) to check for it.
//
// The nil value "-" of the header fields is returned as empty string.
func Parse(line string) (*loggeneric.Log, error) {
	if line == "" {
		return nil, tracederrors.TracedErrorEmptyString("line")
	}

	match := logRegex.FindStringSubmatch(line)
	if match == nil {
		return nil, tracederrors.TracedErrorf("%w", ErrNotRfc5424)
	}

	get := func(name string) string {
		return match[logRegex.SubexpIndex(name)]
	}

	priority, err := strconv.Atoi(get("priority"))
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w: parse priority failed: %s", ErrNotRfc5424, err)
	}

	ret := &loggeneric.Log{
		Format:          loggeneric.FormatRfc5424,
		DeviceTimestamp: valueOrEmpty(get("timestamp")),
		Hostname:        valueOrEmpty(get("hostname")),
		AppName:         valueOrEmpty(get("appname")),
		ProcId:          valueOrEmpty(get("procid")),
		MsgId:           valueOrEmpty(get("msgid")),
		StructuredData:  parseStructuredData(get("sd")),
		Message:         strings.TrimPrefix(get("msg"), "\ufeff"), // Strip the UTF-8 BOM.
		Raw:             line,
	}

	err = ret.SetPriority(priority)
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w: %s", ErrNotRfc5424, err)
	}

	return ret, nil
}

func valueOrEmpty(value string) string {
	if value == "-" {
		return ""
	}

	return value
}

// Parses the structured data. If an SD-ID is used multiple times the parameters are merged.
func parseStructuredData(structuredData string) map[string]map[string]string {
	if structuredData == "-" {
		return nil
	}

	ret := map[string]map[string]string{}

	for _, element := range sdElementRegex.FindAllStringSubmatch(structuredData, -1) {
		id := element[1]

		params, ok := ret[id]
		if !ok {
			params = map[string]string{}
			ret[id] = params
		}

		for _, param := range sdParamRegex.FindAllStringSubmatch(element[2], -1) {
			params[param[1]] = sdValueUnescaper.Replace(param[2])
		}
	}

	return ret
}
