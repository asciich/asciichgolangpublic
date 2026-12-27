package nativesynologynasutils

import (
	"context"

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
// An account which is not an administrator is sufficient.
// No root privileges are required.
func GetVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	info, err := readDsmInfo(ctx, options)
	if err != nil {
		return "", err
	}

	ret := info.VersionString
	if ret == "" {
		return "", tracederrors.TracedErrorf("Synology NAS '%s' returned an empty version string.", info.source)
	}

	logging.LogInfoByCtxf(ctx, "Get version of Synology NAS '%s' finished. Version is '%s'.", info.source, ret)

	return ret, nil
}
