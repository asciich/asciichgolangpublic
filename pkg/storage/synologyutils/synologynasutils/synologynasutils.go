package synologynasutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/nativesynologynasutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

// Reads the currently running version of the Synology NAS and returns it as string (e.g. "DSM 7.2.1-69057 Update 5").
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST, SYNOLOGY_NAS_INSECURE and SYNOLOGY_NAS_SESSION.
//
// The options can be nil. Then the defaults are used.
//
// This function delegates to the native implementation.
func GetVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	return nativesynologynasutils.GetVersionAsString(ctx, options)
}

// Returns the version of the update which is available for the Synology NAS (e.g. "DSM 7.2.2-72806").
// If no update is available an empty string is returned and no error.
//
// The connection is configured the same way as for GetVersionAsString.
// The options can be nil. Then the defaults are used.
//
// Checking for updates requires an account with administrator privileges.
//
// This function delegates to the native implementation.
func GetAvailableVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	return nativesynologynasutils.GetAvailableVersionAsString(ctx, options)
}

// Returns true if an update is available for the Synology NAS.
//
// The connection is configured the same way as for GetVersionAsString.
// The options can be nil. Then the defaults are used.
//
// Checking for updates requires an account with administrator privileges.
//
// This function delegates to the native implementation.
func IsUpdateAvailable(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (bool, error) {
	return nativesynologynasutils.IsUpdateAvailable(ctx, options)
}

// Reads the server name (host name) of the Synology NAS and returns it as string (e.g. "DiskStation").
//
// The connection is configured the same way as for GetVersionAsString.
// The options can be nil. Then the defaults are used.
//
// This function is expected to require an account with administrator privileges.
//
// This function delegates to the native implementation.
func GetServerName(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	return nativesynologynasutils.GetServerName(ctx, options)
}

// Reads the serial number of the Synology NAS and returns it as string.
//
// The connection is configured the same way as for GetVersionAsString.
// The options can be nil. Then the defaults are used.
//
// This function delegates to the native implementation.
func GetSerialNumber(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	return nativesynologynasutils.GetSerialNumber(ctx, options)
}

// Reads the model name of the Synology NAS and returns it as string (e.g. "DS920+").
//
// The connection is configured the same way as for GetVersionAsString.
// The options can be nil. Then the defaults are used.
//
// This function delegates to the native implementation.
func GetModelName(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	return nativesynologynasutils.GetModelName(ctx, options)
}

// Reads the uptime of the Synology NAS and returns the seconds since the last boot.
//
// The connection is configured the same way as for GetVersionAsString.
// The options can be nil. Then the defaults are used.
//
// This function delegates to the native implementation.
func GetUptimeSeconds(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (int64, error) {
	return nativesynologynasutils.GetUptimeSeconds(ctx, options)
}
