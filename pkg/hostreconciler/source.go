package hostreconciler

import "context"

// Source provides the desired state of a host.
//
// Implementations:
//   - DirectorySource: Reads the desired state from a local directory.
type Source interface {
	// GetHostName returns the desired hostname of the host.
	GetHostName(ctx context.Context) (string, error)

	// GetNetworkInterfaces returns the desired network interface configurations of the host.
	// Returns an empty slice (and no error) if no network interfaces are configured.
	GetNetworkInterfaces(ctx context.Context) ([]NetworkInterface, error)

	// GetIPv6Enabled returns the desired IPv6 state of the whole host ('network.ipv6_enabled'):
	//   - nil (and no error) if it is not configured. IPv6 is then left untouched.
	//   - a pointer to true if IPv6 has to be enabled.
	//   - a pointer to false if IPv6 has to be disabled.
	// The change is always permanent (it survives a reboot).
	GetIPv6Enabled(ctx context.Context) (*bool, error)

	// GetBeforeScript returns the shell commands to execute after the packages are installed
	// and before the hostname, network, KVM and docker compose are applied to the host.
	// Returns an empty slice (and no error) if no before_script is configured.
	GetBeforeScript(ctx context.Context) ([]string, error)

	// GetDockerComposeProjects returns the docker compose projects to apply on the host in the order they must be applied.
	// Returns an empty slice (and no error) if no docker compose projects are configured.
	GetDockerComposeProjects(ctx context.Context) ([]DockerComposeProject, error)

	// GetKVMConfig returns the desired KVM configuration of the host.
	// Returns a non nil KVMConfig with all actions disabled (and no error) if no kvm section is configured.
	GetKVMConfig(ctx context.Context) (*KVMConfig, error)

	// GetPackagesConfig returns the desired package configuration of the host.
	// Returns a non nil PackagesConfig with no packages to install (and no error) if no packages section is configured.
	GetPackagesConfig(ctx context.Context) (*PackagesConfig, error)
}
