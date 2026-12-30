package linuxutils_test

import (
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
)

func ExampleDisableIpV6() {
	ctx := contextutils.ContextVerbose()

	// Disable IPv6 on the local machine. Root privileges are required.
	// With 'Persistent' set to true the change survives reboots.
	// This works on Debian derivates like raspbian and on Arch Linux.
	// The function is idempotent: calling it again does not change anything:
	mustutils.Must0(
		linuxutils.DisableIpV6(ctx, &osutilsoption.DisableIpV6Options{Persistent: true}),
	)

	// IPv6 is now disabled:
	enabled := mustutils.Must(linuxutils.IsIpV6Enabled(ctx))
	if enabled {
		panic("IPv6 is expected to be disabled")
	}
}
