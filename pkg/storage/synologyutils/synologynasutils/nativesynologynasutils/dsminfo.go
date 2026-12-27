package nativesynologynasutils

import (
	"context"
	"encoding/json"
	"net/url"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// The 'data' of the response of the API SYNO.DSM.Info method getinfo.
type dsmInfo struct {
	Model         string      `json:"model"`
	Serial        string      `json:"serial"`
	Uptime        json.Number `json:"uptime"`
	VersionString string      `json:"version_string"`

	// The redacted URL of the NAS the info was read from. Used in error messages.
	source string
}

// Reads the DSM info of the NAS using the API SYNO.DSM.Info.
//
// This API is readable by every account, administrator or not.
// A session is opened for the call and closed again before the function returns.
func readDsmInfo(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (*dsmInfo, error) {
	settings, err := getConnectionSettings(ctx, options)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Read DSM info of Synology NAS '%s' started.", settings.baseUrl.Redacted())

	session, err := login(ctx, settings)
	if err != nil {
		return nil, err
	}
	defer logout(ctx, settings, session)

	form := url.Values{}
	form.Set("api", "SYNO.DSM.Info")
	form.Set("version", "2")
	form.Set("method", "getinfo")
	form.Set("_sid", session.sid)

	ret, err := callApi[dsmInfo](ctx, settings, "entry.cgi", form)
	if err != nil {
		return nil, err
	}

	ret.source = settings.baseUrl.Redacted()

	logging.LogInfoByCtxf(ctx, "Read DSM info of Synology NAS '%s' finished.", ret.source)

	return ret, nil
}

// Reads the model name of the Synology NAS and returns it as string (e.g. "DS920+").
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// An account which is not an administrator is sufficient.
// No root privileges are required.
func GetModelName(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	info, err := readDsmInfo(ctx, options)
	if err != nil {
		return "", err
	}

	ret := info.Model
	if ret == "" {
		return "", tracederrors.TracedErrorf("Synology NAS '%s' returned an empty model name.", info.source)
	}

	logging.LogInfoByCtxf(ctx, "Get model name of Synology NAS '%s' finished. Model name is '%s'.", info.source, ret)

	return ret, nil
}

// Reads the serial number of the Synology NAS and returns it as string.
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// An account which is not an administrator is sufficient.
// No root privileges are required.
func GetSerialNumber(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	info, err := readDsmInfo(ctx, options)
	if err != nil {
		return "", err
	}

	ret := info.Serial
	if ret == "" {
		return "", tracederrors.TracedErrorf("Synology NAS '%s' returned an empty serial number.", info.source)
	}

	// The serial number is intentionally not part of the log message.
	logging.LogInfoByCtxf(ctx, "Get serial number of Synology NAS '%s' finished.", info.source)

	return ret, nil
}

// Reads the uptime of the Synology NAS and returns the seconds since the last boot.
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// An account which is not an administrator is sufficient.
// No root privileges are required.
func GetUptimeSeconds(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (int64, error) {
	info, err := readDsmInfo(ctx, options)
	if err != nil {
		return 0, err
	}

	if info.Uptime == "" {
		return 0, tracederrors.TracedErrorf("Synology NAS '%s' did not return an uptime.", info.source)
	}

	ret, err := info.Uptime.Int64()
	if err != nil {
		return 0, tracederrors.TracedErrorf("Synology NAS '%s' returned the invalid uptime '%s'. A whole number of seconds is expected: %w", info.source, info.Uptime.String(), err)
	}

	if ret < 0 {
		return 0, tracederrors.TracedErrorf("Synology NAS '%s' returned the negative uptime '%d'.", info.source, ret)
	}

	logging.LogInfoByCtxf(ctx, "Get uptime of Synology NAS '%s' finished. Uptime is '%d' seconds.", info.source, ret)

	return ret, nil
}
