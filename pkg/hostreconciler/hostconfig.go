package hostreconciler

import (
	"context"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/netutils/networkcardutils/genericnetworkcardutils"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packageurl"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// HostConfigFileName is the name of the file inside a config directory
// which contains the host configuration.
const HostConfigFileName = "host.yaml"

// hostConfig represents the content of the host.yaml file.
type hostConfig struct {
	// Optional shell commands executed after the packages are installed
	// and before the hostname, network, KVM and docker compose are applied.
	BeforeScript []string `yaml:"before_script"`

	// Optional package configuration.
	// The packages are installed before the 'before_script' is executed.
	Packages PackagesConfig `yaml:"packages"`

	Hostname string `yaml:"hostname"`

	Network networkConfig `yaml:"network"`

	// Optional KVM configuration.
	KVM KVMConfig `yaml:"kvm"`
}

// PackagesConfig is the desired package configuration of the host.
//
// It represents the optional 'packages' section of the host.yaml file
// and is returned by Source.GetPackagesConfig.
type PackagesConfig struct {
	// Packages managed by the system-wide package manager of the host.
	System SystemPackagesConfig `yaml:"system"`
}

// SystemPackagesConfig represents the optional 'packages.system' section of the host.yaml file.
type SystemPackagesConfig struct {
	// Entries to install using the system-wide package manager of the host.
	// An entry is either:
	//   - a package name (e.g. 'curl' or 'git') or
	//   - an 'https' URL of a package file (e.g. 'https://example.com/foo_1.0-1_arm64.deb').
	// Already installed packages are left untouched.
	Install []string `yaml:"install"`
}

// hasActions returns true if at least one change is configured for the packages.
func (p *PackagesConfig) hasActions() bool {
	return len(p.System.Install) > 0
}

// validatePackagesInstall returns an error if an entry in 'install' is empty, contains whitespace, starts with '-',
// is defined more than once or is an unsupported package URL.
// An empty list is valid.
func validatePackagesInstall(ctx context.Context, install []string) error {
	seen := map[string]bool{}

	for i, name := range install {
		if strings.TrimSpace(name) == "" {
			return tracederrors.TracedErrorf("Entry '%d' in 'packages.system.install' is empty.", i)
		}

		if strings.ContainsAny(name, " \t\n\r") {
			return tracederrors.TracedErrorf("Package name '%s' in 'packages.system.install' contains whitespace.", name)
		}

		if strings.HasPrefix(name, "-") {
			return tracederrors.TracedErrorf("Package name '%s' in 'packages.system.install' must not start with '-', so it can't be read as a command-line option.", name)
		}

		if packageurl.IsURL(name) {
			err := packageurl.Validate(ctx, name)
			if err != nil {
				return tracederrors.TracedErrorf("Invalid entry in 'packages.system.install': %w", err)
			}
		}

		if seen[name] {
			return tracederrors.TracedErrorf("Package '%s' is defined more than once in 'packages.system.install'.", name)
		}
		seen[name] = true
	}

	return nil
}

// networkConfig represents the optional 'network' section of the host.yaml file.
type networkConfig struct {
	// Optional. Desired IPv6 state of the whole host (all current and future network interfaces):
	//   - nil (not set): IPv6 is left untouched.
	//   - true: IPv6 is enabled.
	//   - false: IPv6 is disabled.
	// The change is applied instantly and is always permanent: it survives a reboot.
	IPv6Enabled *bool `yaml:"ipv6_enabled"`

	Interfaces []NetworkInterface `yaml:"interfaces"`
}

// KVMConfig is the desired KVM configuration of the host.
//
// It represents the optional 'kvm' section of the host.yaml file
// and is returned by Source.GetKVMConfig.
type KVMConfig struct {
	// If true, the KVM packages are installed and libvirtd is ensured to be running (see installkvm.Start).
	// If false, libvirtd is left untouched (it is NOT stopped).
	Start bool `yaml:"start"`

	// If true, the KVM packages are installed and libvirtd is ensured to be enabled/ started on boot (see installkvm.Enable).
	// If false, libvirtd is left untouched (it is NOT disabled).
	Enable bool `yaml:"enable"`
}

// hasActions returns true if at least one change is configured for KVM.
func (k *KVMConfig) hasActions() bool {
	return k.Start || k.Enable
}

// NetworkInterface is the desired configuration of a network interface (network card).
//
// It represents one entry of 'network.interfaces' in the host.yaml file
// and is returned by Source.GetNetworkInterfaces.
type NetworkInterface struct {
	// Name of the network card, e.g. 'enp0s25'.
	Name string `yaml:"name"`

	// Optional name of the layer 2 bridge to create with this network card attached as bridge port, e.g. 'br0'.
	// No bridge is created if empty.
	Layer2Bridge string `yaml:"layer2_bridge"`

	// If true, TSO/GSO/GRO/LRO offloading is deactivated for this network card (running and permanent).
	// If false, the offloading settings are left untouched (they are NOT reactivated).
	DeactivateOffloading bool `yaml:"deactivate_offloading"`
}

const networkInterfaceConfigHint = "Make sure 'name', 'layer2_bridge' and 'deactivate_offloading' are set in the same list item:\n  interfaces:\n    - name: enp0\n      layer2_bridge: br0\n      deactivate_offloading: true"

// validate returns an error if the network interface config is incomplete or invalid.
func (n *NetworkInterface) validate() error {
	if n.Name == "" {
		return tracederrors.TracedErrorf(
			"Missing 'name' in network interface config (layer2_bridge: '%s', deactivate_offloading: '%t'). %s",
			n.Layer2Bridge, n.DeactivateOffloading, networkInterfaceConfigHint,
		)
	}

	err := genericnetworkcardutils.CheckInterfaceName(n.Name)
	if err != nil {
		return err
	}

	if n.Layer2Bridge != "" {
		err = genericnetworkcardutils.CheckLayer2BridgeParameters(n.Layer2Bridge, n.Name)
		if err != nil {
			return err
		}
	}

	return nil
}

// hasActions returns true if at least one change is configured for the network interface.
func (n *NetworkInterface) hasActions() bool {
	return n.Layer2Bridge != "" || n.DeactivateOffloading
}

// validateNetworkInterfaces returns an error if a network interface is invalid or the network interfaces conflict with each other.
// An empty list is valid.
func validateNetworkInterfaces(interfaces []NetworkInterface) error {
	interfaceNames := map[string]bool{}
	bridgeToInterface := map[string]string{}

	for i, iface := range interfaces {
		err := iface.validate()
		if err != nil {
			return tracederrors.TracedErrorf("Invalid entry '%d' in 'network.interfaces': %w", i, err)
		}

		if interfaceNames[iface.Name] {
			return tracederrors.TracedErrorf("Network interface '%s' is defined more than once in 'network.interfaces'.", iface.Name)
		}

		interfaceNames[iface.Name] = true

		if iface.Layer2Bridge == "" {
			continue
		}

		otherInterface, alreadyUsed := bridgeToInterface[iface.Layer2Bridge]
		if alreadyUsed {
			return tracederrors.TracedErrorf(
				"Layer 2 bridge '%s' is used by network interface '%s' and '%s'. Only one network interface per layer 2 bridge is supported.",
				iface.Layer2Bridge, otherInterface, iface.Name,
			)
		}

		bridgeToInterface[iface.Layer2Bridge] = iface.Name
	}

	// Nested bridges are not supported: A configured bridge must not be configured as network interface itself.
	for _, iface := range interfaces {
		if iface.Layer2Bridge != "" && interfaceNames[iface.Layer2Bridge] {
			return tracederrors.TracedErrorf(
				"Layer 2 bridge '%s' of network interface '%s' is itself configured as network interface. Nested bridges are not supported.",
				iface.Layer2Bridge, iface.Name,
			)
		}
	}

	return nil
}

// validateBeforeScript returns an error if an entry of the before_script is empty.
// An empty list is valid.
func validateBeforeScript(beforeScript []string) error {
	for i, entry := range beforeScript {
		if strings.TrimSpace(entry) == "" {
			return tracederrors.TracedErrorf("Entry '%d' in 'before_script' is empty.", i)
		}
	}

	return nil
}
