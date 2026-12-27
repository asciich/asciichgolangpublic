package synologynasutils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func ExampleGetSerialNumber() {
	ctx := context.Background()

	// The connection is configured using the environment variables:
	//   SYNOLOGY_NAS_USERNAME=<username>
	//   SYNOLOGY_NAS_PASSWORD=<password>
	//   SYNOLOGY_NAS_HOST=<ip or hostname of the NAS> (optional)
	//   SYNOLOGY_NAS_INSECURE=true (optional, skips the TLS certificate verification)

	// Read the serial number of the NAS:
	serialNumber := mustutils.Must(synologynasutils.GetSerialNumber(ctx, nil))

	logging.LogInfoByCtxf(ctx, "The serial number of the Synology NAS has '%d' characters.", len(serialNumber))

	// No "Output:" comment since the result depends on the NAS this example is run against.
}
