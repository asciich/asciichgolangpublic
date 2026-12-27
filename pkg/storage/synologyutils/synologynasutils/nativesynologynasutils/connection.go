package nativesynologynasutils

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

const (
	// Environment variable containing the username used to log in.
	ENV_VAR_USERNAME = "SYNOLOGY_NAS_USERNAME"

	// Environment variable containing the password used to log in.
	ENV_VAR_PASSWORD = "SYNOLOGY_NAS_PASSWORD"

	// Environment variable containing the IP, hostname or URL of the NAS.
	ENV_VAR_HOST = "SYNOLOGY_NAS_HOST"

	// Environment variable to skip the TLS certificate verification. Set to "true" to enable.
	ENV_VAR_INSECURE = "SYNOLOGY_NAS_INSECURE"

	// Environment variable containing the session type used to log in ("Core" or "FileStation").
	// If not set the session type is detected automatically.
	ENV_VAR_SESSION = "SYNOLOGY_NAS_SESSION"
)

// Returns the options used to parse the NAS URL.
//
// The defaults are the ones of a DSM out of the box:
// HTTPS on port 5001 and the default hostname 'diskstation'.
func GetUrlParseOptions() *urlsoptions.ParseOptions {
	return &urlsoptions.ParseOptions{
		DefaultScheme: "https",
		DefaultHost:   "diskstation",
		DefaultPort:   5001,
	}
}

type connectionSettings struct {
	baseUrl  *url.URL
	username string
	password string
	client   *http.Client

	// The session type to log in with. Empty if the session type is detected automatically.
	pinnedSession string
}

// Returns the known session types in the order they are tried if the session type is detected automatically.
func getSessionNames() []string {
	return []string{
		synologynasutilsoptions.SessionCore,
		synologynasutilsoptions.SessionFileStation,
	}
}

// Returns the session type to log in with or an empty string if it is detected automatically.
//
// The option has precedence over the environment variable ENV_VAR_SESSION.
func getPinnedSession(options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	value := ""
	source := "option 'Session' (CLI flag '--session')"

	if options != nil {
		value = options.Session
	}

	if value == "" {
		value = os.Getenv(ENV_VAR_SESSION)
		source = "environment variable '" + ENV_VAR_SESSION + "'"
	}

	if value == "" {
		return "", nil
	}

	for _, sessionName := range getSessionNames() {
		if strings.EqualFold(value, sessionName) {
			return sessionName, nil
		}
	}

	return "", tracederrors.TracedErrorf("The session type '%s' set by the %s is invalid. Valid session types are: '%s'.", value, source, strings.Join(getSessionNames(), "', '"))
}

// Returns true if the TLS certificate verification has to be skipped.
//
// This is the case if the option is set or the environment variable ENV_VAR_INSECURE is "true".
func isInsecure(options *synologynasutilsoptions.ConnectionOptions) (bool, error) {
	if options != nil && options.Insecure {
		return true, nil
	}

	value := os.Getenv(ENV_VAR_INSECURE)
	if value == "" {
		return false, nil
	}

	ret, err := strconv.ParseBool(value)
	if err != nil {
		return false, tracederrors.TracedErrorf("Environment variable '%s' has the invalid value '%s'. Use 'true' or 'false': %w", ENV_VAR_INSECURE, value, err)
	}

	return ret, nil
}

// Creates the HTTP client used for all requests to the NAS.
func newHttpClient(insecure bool) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()

	if insecure {
		// Skipping the verification is explicitly requested by the user, see ConnectionOptions.Insecure.
		transport.TLSClientConfig = &tls.Config{
			InsecureSkipVerify: true, //nolint:gosec
		}
	}

	return &http.Client{
		Timeout:   requestTimeout,
		Transport: transport,
	}
}

// Reads the connection settings from the environment variables and the options.
func getConnectionSettings(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (*connectionSettings, error) {
	username := os.Getenv(ENV_VAR_USERNAME)
	if username == "" {
		return nil, tracederrors.TracedErrorf("Environment variable '%s' is not set or empty.", ENV_VAR_USERNAME)
	}

	password := os.Getenv(ENV_VAR_PASSWORD)
	if password == "" {
		return nil, tracederrors.TracedErrorf("Environment variable '%s' is not set or empty.", ENV_VAR_PASSWORD)
	}

	baseUrl, err := urlsutils.ParseUrl(ctx, os.Getenv(ENV_VAR_HOST), GetUrlParseOptions())
	if err != nil {
		return nil, err
	}

	insecure, err := isInsecure(options)
	if err != nil {
		return nil, err
	}

	pinnedSession, err := getPinnedSession(options)
	if err != nil {
		return nil, err
	}

	if insecure {
		logging.LogInfoByCtxf(ctx, "WARNING: TLS certificate verification for Synology NAS '%s' is disabled. The connection is vulnerable to man-in-the-middle attacks.", baseUrl.Redacted())
	}

	sessionInfo := pinnedSession
	if sessionInfo == "" {
		sessionInfo = "auto"
	}

	logging.LogInfoByCtxf(ctx, "Synology NAS connection settings loaded. URL='%s' username='%s' insecure='%t' session='%s'.", baseUrl.Redacted(), username, insecure, sessionInfo)

	ret := &connectionSettings{
		baseUrl:       baseUrl,
		username:      username,
		password:      password,
		client:        newHttpClient(insecure),
		pinnedSession: pinnedSession,
	}

	return ret, nil
}
