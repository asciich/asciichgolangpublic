package synologynasutils_test

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func ExampleGetServerName() {
	ctx := context.Background()

	// The connection is configured using the environment variables:
	//   SYNOLOGY_NAS_USERNAME=<username>
	//   SYNOLOGY_NAS_PASSWORD=<password>
	//   SYNOLOGY_NAS_HOST=<ip or hostname of the NAS> (optional)
	//   SYNOLOGY_NAS_INSECURE=true (optional, skips the TLS certificate verification)

	// Read the server name (host name) of the NAS.
	// This is expected to require an account with administrator privileges:
	serverName := mustutils.Must(synologynasutils.GetServerName(ctx, nil))

	logging.LogInfoByCtxf(ctx, "The server name of the Synology NAS is '%s'.", serverName)

	// No "Output:" comment since the result depends on the NAS this example is run against.
}
