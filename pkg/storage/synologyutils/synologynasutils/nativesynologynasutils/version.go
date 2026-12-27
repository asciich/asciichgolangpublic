package nativesynologynasutils

import (
	"context"
	"net/url"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Reads the currently running version of the Synology NAS and returns it as string (e.g. "DSM 7.2.1-69057 Update 5").
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// A session is opened for the call and closed again before the function returns.
// No root privileges are required.
func GetVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	settings, err := getConnectionSettings(ctx, options)
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Get version of Synology NAS '%s' started.", settings.baseUrl.Redacted())

	session, err := login(ctx, settings)
	if err != nil {
		return "", err
	}
	defer logout(ctx, settings, session)

	form := url.Values{}
	form.Set("api", "SYNO.DSM.Info")
	form.Set("version", "2")
	form.Set("method", "getinfo")
	form.Set("_sid", session.sid)

	info, err := callApi[struct {
		VersionString string `json:"version_string"`
	}](ctx, settings, "entry.cgi", form)
	if err != nil {
		return "", err
	}

	ret := info.VersionString
	if ret == "" {
		return "", tracederrors.TracedErrorf("Synology NAS '%s' returned an empty version string.", settings.baseUrl.Redacted())
	}

	logging.LogInfoByCtxf(ctx, "Get version of Synology NAS '%s' finished. Version is '%s'.", settings.baseUrl.Redacted(), ret)

	return ret, nil
}
