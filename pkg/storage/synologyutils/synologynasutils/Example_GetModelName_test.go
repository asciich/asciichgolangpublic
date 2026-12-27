package synologynasutils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func ExampleGetModelName() {
	ctx := context.Background()

	// The connection is configured using the environment variables:
	//   SYNOLOGY_NAS_USERNAME=<username>
	//   SYNOLOGY_NAS_PASSWORD=<password>
	//   SYNOLOGY_NAS_HOST=<ip or hostname of the NAS> (optional)
	//   SYNOLOGY_NAS_INSECURE=true (optional, skips the TLS certificate verification)

	// Read the model name of the NAS:
	modelName := mustutils.Must(synologynasutils.GetModelName(ctx, nil))

	logging.LogInfoByCtxf(ctx, "The Synology NAS is a '%s'.", modelName)

	// No "Output:" comment since the result depends on the NAS this example is run against.
}
