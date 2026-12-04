package httpgeneric

import (
	"net/http"
	"net/textproto"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// ParseRawHttpHeaders parses raw HTTP response headers as written by `curl --dump-header`.
//
// The raw data can contain multiple header blocks, e.g. for "100 Continue" or redirects.
// Only the headers of the last block (the final response) are returned.
// Both "\r\n" and "\n" line endings are supported. The header names are canonicalized.
func ParseRawHttpHeaders(raw []byte) (http.Header, error) {
	if len(raw) == 0 {
		return nil, tracederrors.TracedError("The raw HTTP headers are empty.")
	}

	text := strings.ReplaceAll(string(raw), "\r\n", "\n")

	lastBlock := ""
	found := false
	for _, block := range strings.Split(text, "\n\n") {
		block = strings.TrimLeft(block, "\n")
		if strings.HasPrefix(block, "HTTP/") {
			lastBlock = block
			found = true
		}
	}

	if !found {
		return nil, tracederrors.TracedError("No HTTP status line found in the raw HTTP headers.")
	}

	ret := http.Header{}
	lastName := ""

	// The first line is the status line.
	lines := strings.Split(strings.TrimRight(lastBlock, "\n"), "\n")
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}

		// Obsolete line folding: A line starting with whitespace continues the previous header value.
		if line[0] == ' ' || line[0] == '\t' {
			if lastName == "" {
				return nil, tracederrors.TracedErrorf("Header continuation line '%s' without a preceding header.", line)
			}

			values := ret[lastName]
			values[len(values)-1] += " " + strings.TrimSpace(line)

			continue
		}

		name, value, ok := strings.Cut(line, ":")
		name = strings.TrimSpace(name)
		if !ok || name == "" {
			return nil, tracederrors.TracedErrorf("Invalid HTTP header line '%s'.", line)
		}

		ret.Add(name, strings.TrimSpace(value))
		lastName = textproto.CanonicalMIMEHeaderKey(name)
	}

	return ret, nil
}
