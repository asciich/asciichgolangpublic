package genericlinuxutils

import (
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// Runtime value: "0" means IPv6 is enabled, "1" means IPv6 is disabled.
	IpV6DisableAllProcPath = "/proc/sys/net/ipv6/conf/all/disable_ipv6"

	// Runtime value for newly created interfaces.
	IpV6DisableDefaultProcPath = "/proc/sys/net/ipv6/conf/default/disable_ipv6"

	IpV6DisableAllSysctlKey     = "net.ipv6.conf.all.disable_ipv6"
	IpV6DisableDefaultSysctlKey = "net.ipv6.conf.default.disable_ipv6"

	// Directory read by systemd-sysctl / procps at boot on Debian derivates and Arch Linux.
	IpV6SysctlDirectoryPath = "/etc/sysctl.d"

	// File used to make disabling IPv6 persistent.
	IpV6SysctlFilePath = "/etc/sysctl.d/99-disable-ipv6.conf"

	// Marker used by the shell based implementations if the proc file does not exist.
	// This is the case if the kernel has no IPv6 support loaded or IPv6 was disabled on the kernel command line.
	IpV6ProcFileMissing = "missing"
)

// GetIpV6SysctlFileContent returns the content of the sysctl file which makes disabling IPv6 persistent.
func GetIpV6SysctlFileContent() string {
	return "# Managed by asciichgolangpublic: IPv6 is disabled.\n" +
		IpV6DisableAllSysctlKey + " = 1\n" +
		IpV6DisableDefaultSysctlKey + " = 1\n"
}

// IsIpV6EnabledByProcValue evaluates the content of the 'disable_ipv6' proc file
// (or the 'missing' marker if the file does not exist) and returns true if IPv6 is enabled.
//
// A missing proc file means IPv6 is not available and therefore not enabled.
func IsIpV6EnabledByProcValue(value string) (bool, error) {
	trimmed := strings.TrimSpace(value)

	switch trimmed {
	case "0":
		return true, nil
	case "1":
		return false, nil
	case IpV6ProcFileMissing:
		return false, nil
	default:
		return false, tracederrors.TracedErrorf("Unexpected value while evaluating if IPv6 is enabled: '%s'", trimmed)
	}
}
