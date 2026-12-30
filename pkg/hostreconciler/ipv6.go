package hostreconciler

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/userutils"
)

// GetDisableIPv6 returns the value of 'network.disable_ipv6' of the host.yaml file.
// Returns false (and no error) if it is not configured.
//
// Does not require root privileges.
func (d *DirectorySource) GetDisableIPv6(ctx context.Context) (bool, error) {
	config, err := d.readHostConfig(ctx)
	if err != nil {
		return false, err
	}

	ret := config.Network.DisableIPv6

	logging.LogInfoByCtxf(ctx, "Read 'network.disable_ipv6' = '%t' from '%s'.", ret, HostConfigFileName)

	return ret, nil
}

// checkIPv6Privileges returns an error if IPv6 has to be disabled but the current process has no root privileges.
// Nothing is checked if 'disableIPv6' is false.
// Called before any change is applied, so the host is never left in a half applied state.
func checkIPv6Privileges(ctx context.Context, disableIPv6 bool) error {
	if !disableIPv6 {
		return nil
	}

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	if err != nil {
		return err
	}

	if !isRoot {
		return tracederrors.TracedError("Root privileges are required to disable IPv6 ('network.disable_ipv6' is true).")
	}

	return nil
}

// reconcileIPv6 disables IPv6 on the current host if 'disableIPv6' is true.
//
// The change is always permanent: It is applied instantly and survives a reboot
// (see linuxutils.DisableIpV6 with 'Persistent' set).
//
// Reconciliation is additive: If 'disableIPv6' is false IPv6 is left untouched. It is NOT re-enabled.
//
// Requires root privileges if 'disableIPv6' is true.
// This function is idempotent.
func reconcileIPv6(ctx context.Context, disableIPv6 bool) error {
	if !disableIPv6 {
		logging.LogInfoByCtxf(ctx, "'network.disable_ipv6' is not set. Nothing to reconcile for IPv6.")
		return nil
	}

	logging.LogInfoByCtxf(ctx, "Reconcile IPv6 (disable, permanent) started.")

	err := linuxutils.DisableIpV6(ctx, &osutilsoption.DisableIpV6Options{Persistent: true})
	if err != nil {
		return tracederrors.TracedErrorf("Disable IPv6 failed: %w", err)
	}

	logging.LogInfoByCtxf(ctx, "Reconcile IPv6 (disable, permanent) finished.")

	return nil
}
