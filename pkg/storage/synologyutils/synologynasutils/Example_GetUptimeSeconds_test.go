package synologynasutils_test

import (
	"context"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func ExampleGetUptimeSeconds() {
	ctx := context.Background()

	// The connection is configured using the environment variables:
	//   SYNOLOGY_NAS_USERNAME=<username>
	//   SYNOLOGY_NAS_PASSWORD=<password>
	//   SYNOLOGY_NAS_HOST=<ip or hostname of the NAS> (optional)
	//   SYNOLOGY_NAS_INSECURE=true (optional, skips the TLS certificate verification)

	// Read the seconds since the last boot of the NAS:
	uptimeSeconds := mustutils.Must(synologynasutils.GetUptimeSeconds(ctx, nil))

	uptime := time.Duration(uptimeSeconds) * time.Second

	logging.LogInfoByCtxf(ctx, "The Synology NAS is running for '%s'.", uptime)

	// No "Output:" comment since the result depends on the NAS this example is run against.
}
