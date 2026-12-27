package nativesynologynasutils

import (
	"context"
	"net/url"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// The 'data' of the response of the API SYNO.Core.Network method get.
type networkData struct {
	ServerName string `json:"server_name"`
}

// Reads the server name (host name) of the Synology NAS and returns it as string (e.g. "DiskStation").
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// The API SYNO.Core.Network is used. It is expected to require an account with administrator privileges.
// Without them the NAS answers with the error code 105, which is returned as error.
// No root privileges are required.
func GetServerName(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	settings, err := getConnectionSettings(ctx, options)
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Get server name of Synology NAS '%s' started.", settings.baseUrl.Redacted())

	session, err := login(ctx, settings)
	if err != nil {
		return "", err
	}
	defer logout(ctx, settings, session)

	form := url.Values{}
	form.Set("api", "SYNO.Core.Network")
	form.Set("version", "1")
	form.Set("method", "get")
	form.Set("_sid", session.sid)

	data, err := callApi[networkData](ctx, settings, "entry.cgi", form)
	if err != nil {
		return "", err
	}

	ret := data.ServerName
	if ret == "" {
		return "", tracederrors.TracedErrorf("Synology NAS '%s' returned an empty server name.", settings.baseUrl.Redacted())
	}

	logging.LogInfoByCtxf(ctx, "Get server name of Synology NAS '%s' finished. Server name is '%s'.", settings.baseUrl.Redacted(), ret)

	return ret, nil
}
