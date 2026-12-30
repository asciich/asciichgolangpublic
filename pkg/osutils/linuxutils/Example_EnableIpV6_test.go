package linuxutils_test

import (
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
)

func ExampleEnableIpV6() {
	ctx := contextutils.ContextVerbose()

	// Enable IPv6 on the local machine. Root privileges are required.
	// With 'Persistent' set to true the persistent disable configuration (written by DisableIpV6) is removed,
	// so IPv6 stays enabled after a reboot.
	// The function is idempotent: calling it again does not change anything:
	mustutils.Must0(
		linuxutils.EnableIpV6(ctx, &osutilsoption.EnableIpV6Options{Persistent: true}),
	)

	// IPv6 is now enabled:
	enabled := mustutils.Must(linuxutils.IsIpV6Enabled(ctx))
	if !enabled {
		panic("IPv6 is expected to be enabled")
	}
}
