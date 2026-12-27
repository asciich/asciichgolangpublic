package synologynasutils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func ExampleGetAvailableVersionAsString() {
	ctx := context.Background()

	// The connection is configured using the environment variables:
	//   SYNOLOGY_NAS_USERNAME=<username>
	//   SYNOLOGY_NAS_PASSWORD=<password>
	//   SYNOLOGY_NAS_HOST=<ip or hostname of the NAS> (optional)
	//   SYNOLOGY_NAS_INSECURE=true (optional, skips the TLS certificate verification)

	// Read the version of the available update:
	version := mustutils.Must(synologynasutils.GetAvailableVersionAsString(ctx, nil))

	if version == "" {
		// An empty string means there is no update available.
		logging.LogInfoByCtxf(ctx, "The Synology NAS is up to date.")
	} else {
		logging.LogInfoByCtxf(ctx, "The update to version '%s' is available.", version)
	}

	// No "Output:" comment since the result depends on the NAS this example is run against.
}
