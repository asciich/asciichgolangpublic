package hostreconciler

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/hostreconciler/hostreconcileroptions"
	"github.com/asciich/asciichgolangpublic/pkg/hostsutils/hostsutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/hostsutils/nativehost"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// ReconcileOnce runs a single reconciliation of the current host against the
// desired state provided by the given source.
//
// The whole desired state is read from the source and validated before anything is executed or changed.
// If the source fails or returns an invalid state, the host is left untouched.
//
// The following steps are performed in this order:
// - Reconciles the desired packages:
//   - Installs missing system packages using the detected system-wide package manager.
//
// - Runs the 'before_script' entries. The packages are already installed at this point.
// If one entry fails, the following steps are not applied to the host.
// - Applies the desired hostname.
// - Sets the IPv6 state if requested ('network.ipv6_enabled', see linuxutils.EnableIpV6 and linuxutils.DisableIpV6).
// The change is always permanent.
// This happens before the network interfaces, so bridges are created with the desired IPv6 state already in place.
// - Reconciles all desired network interfaces:
//   - Deactivates offloading if requested (see networkcardutils.DeactivateOffloading).
//   - Ensures the layer 2 bridge exists if requested (see networkcardutils.CreateLayer2Bridge).
//
// - Reconciles KVM:
//   - Ensures libvirtd is enabled if requested (see installkvm.Enable).
//   - Ensures libvirtd is running if requested (see installkvm.Start).
//
// - Ensures all services of the docker compose projects are up (one project after the other).
//
// Reconciliation is additive: Removed packages, bridges, offloading settings, KVM settings or whole docker compose projects are NOT reverted.
// Exception: 'network.ipv6_enabled' is applied in both directions while it is set. Removing it leaves IPv6 untouched.
// Services removed from an existing docker compose file are removed (orphans).
//
// Only changes which differ from the desired state are applied, so it is safe
// to call this function repeatedly (idempotent). Exception: The 'before_script' entries
// are executed on every call and must be idempotent themselves.
//
// Requires root privileges if packages are to be installed, the IPv6 state is set, at least one network interface action or at least one KVM action is configured.
// Requires access to the docker daemon if at least one docker compose project is configured.
func ReconcileOnce(ctx context.Context, source Source, options *hostreconcileroptions.RunOptions) error {
	if source == nil {
		return tracederrors.TracedErrorNil("source")
	}

	if options == nil {
		options = &hostreconcileroptions.RunOptions{}
	}

	logging.LogInfoByCtxf(ctx, "Reconcile host started.")

	// Read and validate the complete desired state before anything is executed or changed:
	beforeScript, err := source.GetBeforeScript(ctx)
	if err != nil {
		return err
	}

	err = validateBeforeScript(beforeScript)
	if err != nil {
		return err
	}

	hostname, err := source.GetHostName(ctx)
	if err != nil {
		return err
	}

	if hostname == "" {
		return tracederrors.TracedError("source returned an empty hostname")
	}

	networkInterfaces, err := source.GetNetworkInterfaces(ctx)
	if err != nil {
		return err
	}

	err = validateNetworkInterfaces(networkInterfaces)
	if err != nil {
		return err
	}

	ipv6Enabled, err := source.GetIPv6Enabled(ctx)
	if err != nil {
		return err
	}

	kvmConfig, err := source.GetKVMConfig(ctx)
	if err != nil {
		return err
	}

	if kvmConfig == nil {
		return tracederrors.TracedError("source returned a nil KVM config")
	}

	packagesConfig, err := source.GetPackagesConfig(ctx)
	if err != nil {
		return err
	}

	if packagesConfig == nil {
		return tracederrors.TracedError("source returned a nil packages config")
	}

	err = validatePackagesInstall(ctx, packagesConfig.System.Install)
	if err != nil {
		return err
	}

	dockerComposeProjects, err := source.GetDockerComposeProjects(ctx)
	if err != nil {
		return err
	}

	err = validateDockerComposeProjects(dockerComposeProjects)
	if err != nil {
		return err
	}

	// Check privileges before any change is applied:
	err = checkKVMPrivileges(ctx, kvmConfig)
	if err != nil {
		return err
	}

	err = checkPackagesPrivileges(ctx, packagesConfig)
	if err != nil {
		return err
	}

	err = checkIPv6Privileges(ctx, ipv6Enabled)
	if err != nil {
		return err
	}

	// Packages are installed first, so the before_script and all later steps
	// (e.g. 'docker.io' for the compose deployments) can rely on them:
	err = reconcilePackages(ctx, packagesConfig)
	if err != nil {
		return err
	}

	// Run the before_script after the packages are installed and before the remaining changes are applied:
	err = runBeforeScript(ctx, beforeScript)
	if err != nil {
		return err
	}

	// Apply the desired state:
	err = reconcileHostname(ctx, hostname)
	if err != nil {
		return err
	}

	// IPv6 is set before the network interfaces are reconciled so new interfaces (e.g. bridges) are created with the desired IPv6 state.
	err = reconcileIPv6(ctx, ipv6Enabled)
	if err != nil {
		return err
	}

	err = reconcileNetworkInterfaces(ctx, networkInterfaces)
	if err != nil {
		return err
	}

	// KVM is applied after the network so the bridges (e.g. 'br0') used by the virtual machines are already in place.
	err = reconcileKVM(ctx, kvmConfig)
	if err != nil {
		return err
	}

	// Docker compose is applied last so the network (e.g. bridges) is already in place.
	err = reconcileDockerComposeProjects(ctx, dockerComposeProjects, options)
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Reconcile host finished.")

	return nil
}

// reconcileHostname applies the desired 'hostname' to the current host.
func reconcileHostname(ctx context.Context, hostname string) error {
	if hostname == "" {
		return tracederrors.TracedErrorEmptyString("hostname")
	}

	logging.LogInfoByCtxf(ctx, "Reconcile hostname '%s' started.", hostname)

	host := nativehost.NewNativeHost()
	err := host.SetHostName(ctx, hostname, &hostsutilsoptions.SetHostnameOptions{})
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Reconcile hostname '%s' finished.", hostname)

	return nil
}
