package hostreconciler

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/userutils"
)

// GetIPv6Enabled returns the value of 'network.ipv6_enabled' of the host.yaml file.
// Returns nil (and no error) if it is not configured. IPv6 is then left untouched.
//
// Does not require root privileges.
func (d *DirectorySource) GetIPv6Enabled(ctx context.Context) (*bool, error) {
	config, err := d.readHostConfig(ctx)
	if err != nil {
		return nil, err
	}

	if config.Network.IPv6Enabled == nil {
		logging.LogInfoByCtxf(ctx, "'network.ipv6_enabled' is not set in '%s'. IPv6 is left untouched.", HostConfigFileName)
		return nil, nil
	}

	// Return a copy so callers can not modify the parsed config.
	value := *config.Network.IPv6Enabled
	ret := &value

	logging.LogInfoByCtxf(ctx, "Read 'network.ipv6_enabled' = '%t' from '%s'.", value, HostConfigFileName)

	return ret, nil
}

// checkIPv6Privileges returns an error if the IPv6 state has to be set but the current process has no root privileges.
// Nothing is checked if 'ipv6Enabled' is nil (not configured).
// Called before any change is applied, so the host is never left in a half applied state.
func checkIPv6Privileges(ctx context.Context, ipv6Enabled *bool) error {
	if ipv6Enabled == nil {
		return nil
	}

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	if err != nil {
		return err
	}

	if !isRoot {
		return tracederrors.TracedErrorf("Root privileges are required to set the IPv6 state ('network.ipv6_enabled' is '%t').", *ipv6Enabled)
	}

	return nil
}

// reconcileIPv6 brings IPv6 on the current host to the desired state:
//   - nil: Nothing is changed.
//   - true: IPv6 is enabled (see linuxutils.EnableIpV6).
//   - false: IPv6 is disabled (see linuxutils.DisableIpV6).
//
// The change is always permanent: It is applied instantly and survives a reboot
// ('Persistent' is set for both directions).
//
// Requires root privileges if 'ipv6Enabled' is not nil.
// This function is idempotent.
func reconcileIPv6(ctx context.Context, ipv6Enabled *bool) error {
	if ipv6Enabled == nil {
		logging.LogInfoByCtxf(ctx, "'network.ipv6_enabled' is not set. Nothing to reconcile for IPv6.")
		return nil
	}

	if *ipv6Enabled {
		logging.LogInfoByCtxf(ctx, "Reconcile IPv6 (enable, permanent) started.")

		err := linuxutils.EnableIpV6(ctx, &osutilsoption.EnableIpV6Options{Persistent: true})
		if err != nil {
			return tracederrors.TracedErrorf("Enable IPv6 failed: %w", err)
		}

		logging.LogInfoByCtxf(ctx, "Reconcile IPv6 (enable, permanent) finished.")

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
