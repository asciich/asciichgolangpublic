package synologynasutils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func ExampleIsUpdateAvailable() {
	ctx := context.Background()

	// The connection is configured using the environment variables:
	//   SYNOLOGY_NAS_USERNAME=<username>
	//   SYNOLOGY_NAS_PASSWORD=<password>
	//   SYNOLOGY_NAS_HOST=<ip or hostname of the NAS> (optional)
	//   SYNOLOGY_NAS_INSECURE=true (optional, skips the TLS certificate verification)

	// Check if an update is available:
	updateAvailable := mustutils.Must(synologynasutils.IsUpdateAvailable(ctx, nil))

	if updateAvailable {
		logging.LogInfoByCtxf(ctx, "An update for the Synology NAS is available.")
	} else {
		logging.LogInfoByCtxf(ctx, "The Synology NAS is up to date.")
	}

	// No "Output:" comment since the result depends on the NAS this example is run against.
}
