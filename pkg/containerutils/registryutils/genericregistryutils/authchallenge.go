package genericregistryutils

import (
	"net/url"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// AuthChallenge is a parsed "WWW-Authenticate" response header of a registry.
type AuthChallenge struct {
	// Scheme in lower case, e.g. "bearer" or "basic".
	Scheme string

	// Parameters with lower case keys, e.g. "realm", "service" and "scope".
	Params map[string]string
}

// ParseAuthChallenge parses a "WWW-Authenticate" header with a single challenge, e.g.
//
//	Bearer realm="https://harbor.example.com/service/token",service="harbor-registry",scope="repository:project/app:pull"
//
// The scheme and the parameter keys are case-insensitive. Quoted values may contain commas.
// Headers containing multiple challenges are not supported.
func ParseAuthChallenge(header string) (*AuthChallenge, error) {
	header = strings.TrimSpace(header)
	if header == "" {
		return nil, tracederrors.TracedErrorEmptyString("header")
	}

	scheme, rest, _ := strings.Cut(header, " ")

	ret := &AuthChallenge{
		Scheme: strings.ToLower(scheme),
		Params: map[string]string{},
	}

	rest = strings.TrimSpace(rest)
	for rest != "" {
		key, afterKey, ok := strings.Cut(rest, "=")
		key = strings.ToLower(strings.TrimSpace(key))
		if !ok || key == "" || strings.ContainsAny(key, " \t,\"") {
			return nil, tracederrors.TracedErrorf("Unable to parse the authentication challenge '%s'. Only a single challenge with key=value parameters is supported.", header)
		}

		afterKey = strings.TrimLeft(afterKey, " \t")

		var value string
		if strings.HasPrefix(afterKey, `"`) {
			var err error
			value, rest, err = readQuotedString(afterKey)
			if err != nil {
				return nil, tracederrors.TracedErrorf("Unable to parse the authentication challenge '%s': %w", header, err)
			}
		} else {
			value, rest, _ = strings.Cut(afterKey, ",")
			value = strings.TrimSpace(value)
		}

		ret.Params[key] = value

		rest = strings.TrimLeft(rest, " \t,")
	}

	return ret, nil
}

// readQuotedString reads a quoted string at the start of s and returns its value and the remaining text.
func readQuotedString(s string) (value string, rest string, err error) {
	var sb strings.Builder

	escaped := false
	for i := 1; i < len(s); i++ {
		c := s[i]

		switch {
		case escaped:
			sb.WriteByte(c)
			escaped = false
		case c == '\\':
			escaped = true
		case c == '"':
			return sb.String(), s[i+1:], nil
		default:
			sb.WriteByte(c)
		}
	}

	return "", "", tracederrors.TracedError("quoted string is not terminated")
}

// GetBearerTokenUrl returns the URL to request an anonymous token for a "bearer" challenge.
//
// The "service" and "scope" of the challenge are added as query parameters to the "realm".
// An error is returned if the challenge is not a bearer challenge or the realm is not a http(s) URL.
func GetBearerTokenUrl(challenge *AuthChallenge) (string, error) {
	if challenge == nil {
		return "", tracederrors.TracedErrorNil("challenge")
	}

	if challenge.Scheme != "bearer" {
		return "", tracederrors.TracedErrorf("The authentication scheme '%s' is not 'bearer'.", challenge.Scheme)
	}

	realm := challenge.Params["realm"]
	if realm == "" {
		return "", tracederrors.TracedError("The bearer challenge has no realm.")
	}

	parsed, err := url.Parse(realm)
	if err != nil {
		return "", tracederrors.TracedErrorf("The realm '%s' is not a valid URL: %w", realm, err)
	}

	if (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return "", tracederrors.TracedErrorf("The realm '%s' is not a http(s) URL.", realm)
	}

	query := parsed.Query()
	if service := challenge.Params["service"]; service != "" {
		query.Set("service", service)
	}
	if scope := challenge.Params["scope"]; scope != "" {
		query.Set("scope", scope)
	}
	parsed.RawQuery = query.Encode()

	return parsed.String(), nil
}
