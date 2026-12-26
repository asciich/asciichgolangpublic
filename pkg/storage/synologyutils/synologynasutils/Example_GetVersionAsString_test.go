package synologynasutils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

func ExampleGetVersionAsString() {
	ctx := context.Background()

	// The connection is configured using the environment variables:
	//   SYNOLOGY_NAS_USERNAME=<username>
	//   SYNOLOGY_NAS_PASSWORD=<password>
	//   SYNOLOGY_NAS_HOST=<ip or hostname of the NAS> (optional)
	//   SYNOLOGY_NAS_INSECURE=true (optional, skips the TLS certificate verification)

	// Read the currently running version of the NAS:
	version := mustutils.Must(synologynasutils.GetVersionAsString(ctx, nil))

	logging.LogInfoByCtxf(ctx, "The Synology NAS runs version '%s'.", version)

	// A NAS with a self-signed certificate needs the insecure option:
	version = mustutils.Must(synologynasutils.GetVersionAsString(ctx, &synologynasutilsoptions.ConnectionOptions{
		Insecure: true,
	}))

	logging.LogInfoByCtxf(ctx, "The Synology NAS runs version '%s'.", version)

	// No "Output:" comment since the result depends on the NAS this example is run against.
}
