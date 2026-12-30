package linuxutils_test

import (
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
)

func ExampleIsIpV6Enabled() {
	ctx := contextutils.ContextVerbose()

	// Evaluate if IPv6 is enabled on the local machine.
	// No root privileges are required for this check:
	enabled := mustutils.Must(linuxutils.IsIpV6Enabled(ctx))

	if enabled {
		logging.LogInfoByCtxf(ctx, "IPv6 is enabled.")
	} else {
		logging.LogInfoByCtxf(ctx, "IPv6 is not enabled.")
	}
}
