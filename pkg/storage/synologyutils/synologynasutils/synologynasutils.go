package synologynasutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/nativesynologynasutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

// Reads the currently running version of the Synology NAS and returns it as string (e.g. "DSM 7.2.1-69057 Update 5").
//
// The connection is configured using the environment variables
// SYNOLOGY_NAS_USERNAME, SYNOLOGY_NAS_PASSWORD and optionally SYNOLOGY_NAS_HOST and SYNOLOGY_NAS_INSECURE.
//
// The options can be nil. Then the defaults are used.
//
// This function delegates to the native implementation.
func GetVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error) {
	return nativesynologynasutils.GetVersionAsString(ctx, options)
}
