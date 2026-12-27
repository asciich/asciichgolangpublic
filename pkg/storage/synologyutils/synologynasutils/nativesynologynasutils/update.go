package nativesynologynasutils

import (
	"context"
	"net/url"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// The update information as returned by the DSM Web API.
type updateInfoData struct {
	Available bool   `json:"available"`
	Version   string `json:"version"`
}

// The 'data' of the response of the update check.
//
// The update information is read from 'update' and, as fallback, from the top level.
type updateCheckData struct {
	Update *updateInfoData `json:"update"`

	Available bool   `json:"available"`
	Version   string `json:"version"`
}

// Returns the update information of the response.
func (u *updateCheckData) getUpdateInfo() updateInfoData {
	if u.Update != nil {
		return *u.Update
	}

	return updateInfoData{
		Available: u.Available,
		Version:   u.Version,
	}
}

// Asks the NAS if an update is available.
//
// A session is opened for the call and closed again before the function returns.
func checkForUpdate(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (*updateInfoData, error) {
	settings, err := getConnectionSettings(ctx, options)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Check for update of Synology NAS '%s' started.", settings.baseUrl.Redacted())

	session, err := login(ctx, settings)
	if err != nil {
		return nil, err
	}
	defer logout(ctx, settings, session)

	form := url.Values{}
	form.Set("api", "SYNO.Core.Upgrade.Server")
	form.Set("version", "1")
	form.Set("method", "check")
	form.Set("_sid", session.sid)

	data, err := callApi[updateCheckData](ctx, settings, "entry.cgi", form)
	if err != nil {
		return nil, err
	}

	ret := data.getUpdateInfo()

	logging.LogInfoByCtxf(ctx, "Check for update of Synology NAS '%s' finished. Update available is '%t'.", settings.baseUrl.Redacted(), ret.Available)

	return &ret, nil
}

// Returns the version of the update which is available for the Synology NAS (e.g. "DSM 7.2.2-72806").
//
// If no update is available an empty string is returned and no error.
// Use IsUpdateAvailable to find out if an update is available.
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// Checking for updates requires an account with administrator privileges.
// No root privileges are required.
func GetAvailableVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	info, err := checkForUpdate(ctx, options)
	if err != nil {
		return "", err
	}

	if !info.Available {
		logging.LogInfoByCtxf(ctx, "No update available for the Synology NAS. Returning an empty version.")
		return "", nil
	}

	ret := info.Version
	if ret == "" {
		return "", tracederrors.TracedErrorf("The Synology NAS reports an available update but returned an empty version string.")
	}

	return ret, nil
}

// Returns true if an update is available for the Synology NAS.
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// Checking for updates requires an account with administrator privileges.
// No root privileges are required.
func IsUpdateAvailable(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (bool, error) {
	info, err := checkForUpdate(ctx, options)
	if err != nil {
		return false, err
	}

	return info.Available, nil
}
