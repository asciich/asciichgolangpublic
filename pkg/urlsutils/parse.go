package urlsutils

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/netutils/iputils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

var (
	// ErrEmptyURL is returned if the input is empty and no DefaultHost is set.
	ErrEmptyURL = errors.New("empty URL")

	// ErrMissingScheme is returned if neither the input nor the options provide a scheme.
	ErrMissingScheme = errors.New("missing scheme")

	// ErrMissingHost is returned if neither the input nor the options provide a host.
	ErrMissingHost = errors.New("missing host")

	// ErrInvalidPort is returned if a port in the input or in the options is invalid.
	ErrInvalidPort = errors.New("invalid port")
)

const maxPort = 65535

// urlParts are the pieces of an input string which are needed to apply the defaults.
type urlParts struct {
	scheme string

	// userinfo including the trailing '@', or empty if there is no userinfo.
	userinfo string

	// host without brackets.
	host string

	port string

	// Everything after the authority: path, query and fragment as given.
	remainder string
}

// ParseUrl parses toParse as URL and applies the defaults given in options.
//
// Rules (see urlsutils.spec.md for the full specification):
//   - Scheme, hostname and port are only taken from options if the input does not provide them.
//   - Explicit values in the input are never overridden.
//   - Userinfo, path, query and fragment are preserved as given.
//   - Leading and trailing whitespace is trimmed.
//   - A nil options behaves like an empty ParseOptions.
//   - Depending on the defaults even an empty string is accepted.
//
// Inputs without a scheme and without a leading '//' are interpreted as "<host>[:<port>][/<path>]",
// so 'docs/page' is parsed as host 'docs' with path '/page'.
func ParseUrl(ctx context.Context, toParse string, options *urlsoptions.ParseOptions) (*url.URL, error) {
	if ctx == nil {
		return nil, tracederrors.TracedErrorNil("ctx")
	}

	err := ctx.Err()
	if err != nil {
		return nil, tracederrors.TracedErrorf("Parse URL aborted: %w", err)
	}

	if options == nil {
		options = &urlsoptions.ParseOptions{}
	}

	err = validateParseOptions(options)
	if err != nil {
		return nil, err
	}

	trimmed := strings.TrimSpace(toParse)
	if trimmed == "" && options.DefaultHost == "" {
		return nil, tracederrors.TracedErrorf("%w: the input is empty and no DefaultHost is set.", ErrEmptyURL)
	}

	parts, err := splitUrl(trimmed)
	if err != nil {
		return nil, err
	}

	scheme := parts.scheme
	if scheme == "" {
		scheme = options.DefaultScheme
	}
	if scheme == "" {
		return nil, tracederrors.TracedErrorf("%w: the input has no scheme and no DefaultScheme is set.", ErrMissingScheme)
	}

	host := parts.host
	if host == "" {
		host = options.DefaultHost
	}
	if host == "" {
		return nil, tracederrors.TracedErrorf("%w: the input has no host and no DefaultHost is set.", ErrMissingHost)
	}

	isIPv6 := strings.Contains(host, ":")
	if isIPv6 {
		err = iputils.CheckValidIPv6(ctx, host)
		if err != nil {
			return nil, err
		}
	}

	port := parts.port
	if port == "" && options.DefaultPort != 0 {
		port = strconv.Itoa(options.DefaultPort)
	}

	hostPort := host
	if isIPv6 {
		hostPort = "[" + host + "]"
	}
	if port != "" {
		hostPort += ":" + port
	}

	ret, err := url.Parse(scheme + "://" + parts.userinfo + hostPort + parts.remainder)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to parse the URL after applying the defaults: %w", err)
	}

	logging.LogInfoByCtxf(ctx, "Parse URL finished. Result is '%s'.", ret.Redacted())

	return ret, nil
}

// ParseUrlAsString performs ParseUrl but additionally returns the URL directly as string.
//
// The returned string is exactly the result of url.URL.String() of the URL returned by ParseUrl.
// Be aware that this includes a password if the input contains one.
// In case of an error an empty string and the error of ParseUrl are returned.
func ParseUrlAsString(ctx context.Context, toParse string, options *urlsoptions.ParseOptions) (string, error) {
	parsed, err := ParseUrl(ctx, toParse, options)
	if err != nil {
		return "", err
	}

	ret := parsed.String()

	return ret, nil
}

func validateParseOptions(options *urlsoptions.ParseOptions) error {
	if options.DefaultScheme != "" && !isValidScheme(options.DefaultScheme) {
		return tracederrors.TracedErrorf("Invalid DefaultScheme '%s'.", options.DefaultScheme)
	}

	if options.DefaultPort < 0 || options.DefaultPort > maxPort {
		return tracederrors.TracedErrorf("%w: DefaultPort '%d' is out of range 0-%d.", ErrInvalidPort, options.DefaultPort, maxPort)
	}

	return nil
}

// splitUrl splits the input into the pieces needed to apply the defaults.
//
// url.Parse is intentionally not used here: it can not reliably tell if an input
// like 'localhost:3000' has a scheme or a port.
func splitUrl(s string) (*urlParts, error) {
	ret := &urlParts{}

	rest := s
	i := strings.Index(s, "://")
	if i > 0 && isValidScheme(s[:i]) {
		ret.scheme = s[:i]
		rest = s[i+len("://"):]
	} else if strings.HasPrefix(s, "//") {
		rest = strings.TrimPrefix(s, "//")
	}

	authorityEnd := strings.IndexAny(rest, "/?#")
	if authorityEnd < 0 {
		authorityEnd = len(rest)
	}

	authority := rest[:authorityEnd]
	ret.remainder = rest[authorityEnd:]

	at := strings.LastIndex(authority, "@")
	if at >= 0 {
		ret.userinfo = authority[:at+1]
		authority = authority[at+1:]
	}

	host, port, err := splitHostPort(authority)
	if err != nil {
		return nil, err
	}

	ret.host = host
	ret.port = port

	return ret, nil
}

// splitHostPort splits the authority (without userinfo) into hostname and port.
// IPv6 addresses are returned without brackets.
func splitHostPort(authority string) (host string, port string, err error) {
	if authority == "" {
		return "", "", nil
	}

	if strings.HasPrefix(authority, "[") {
		end := strings.Index(authority, "]")
		if end < 0 {
			return "", "", tracederrors.TracedErrorf("Invalid host '%s': missing closing ']'.", authority)
		}

		host = authority[1:end]
		afterHost := authority[end+1:]

		if afterHost != "" {
			if !strings.HasPrefix(afterHost, ":") {
				return "", "", tracederrors.TracedErrorf("Invalid host '%s': unexpected characters after ']'.", authority)
			}
			port = strings.TrimPrefix(afterHost, ":")
		}
	} else {
		if strings.Count(authority, ":") > 1 {
			return "", "", tracederrors.TracedErrorf("Invalid host '%s': IPv6 addresses must be written in brackets.", authority)
		}

		host, port, _ = strings.Cut(authority, ":")
	}

	if port != "" {
		portNumber, err := strconv.ParseUint(port, 10, 16)
		if err != nil || portNumber == 0 {
			return "", "", tracederrors.TracedErrorf("%w: '%s' is not in the range 1-%d.", ErrInvalidPort, port, maxPort)
		}
	}

	return host, port, nil
}

func isValidScheme(scheme string) bool {
	if scheme == "" {
		return false
	}

	for i, c := range scheme {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
			// always valid
		case i > 0 && (c >= '0' && c <= '9' || c == '+' || c == '-' || c == '.'):
			// valid but not as first character
		default:
			return false
		}
	}

	return true
}
