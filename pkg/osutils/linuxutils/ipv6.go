package linuxutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils/nativelinuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
)

// IsIpV6Enabled returns true if IPv6 is enabled on the local machine.
//
// No root privileges are required.
func IsIpV6Enabled(ctx context.Context) (bool, error) {
	return nativelinuxutils.IsIpV6Enabled(ctx)
}

// DisableIpV6 disables IPv6 on the local machine.
//
// With options.Persistent the change survives reboots.
// Works on Debian derivates like raspbian and on Arch Linux.
//
// This function requires root privileges.
func DisableIpV6(ctx context.Context, options *osutilsoption.DisableIpV6Options) error {
	return nativelinuxutils.DisableIpV6(ctx, options)
}

// EnableIpV6 enables IPv6 on the local machine.
//
// With options.Persistent the persistent disable configuration written by DisableIpV6 is removed,
// so IPv6 stays enabled after a reboot.
// Works on Debian derivates like raspbian and on Arch Linux.
//
// This function requires root privileges.
func EnableIpV6(ctx context.Context, options *osutilsoption.EnableIpV6Options) error {
	return nativelinuxutils.EnableIpV6(ctx, options)
}
