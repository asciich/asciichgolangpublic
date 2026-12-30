package nativelinuxutils

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils/genericlinuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/userutils"
)

// readIpV6ProcValue returns the content of the given 'disable_ipv6' proc file
// or the 'missing' marker if the file does not exist.
func readIpV6ProcValue(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return genericlinuxutils.IpV6ProcFileMissing, nil
		}

		return "", tracederrors.TracedErrorf("Failed to read '%s': %w", path, err)
	}

	return string(content), nil
}

// IsIpV6Enabled returns true if IPv6 is enabled on the local machine.
//
// IPv6 is considered not enabled if the kernel does not provide the IPv6 sysctl settings at all.
//
// No root privileges are required.
func IsIpV6Enabled(ctx context.Context) (bool, error) {
	logging.LogInfoByCtxf(ctx, "Evaluate if IPv6 is enabled started.")

	value, err := readIpV6ProcValue(genericlinuxutils.IpV6DisableAllProcPath)
	if err != nil {
		return false, err
	}

	enabled, err := genericlinuxutils.IsIpV6EnabledByProcValue(value)
	if err != nil {
		return false, err
	}

	if enabled {
		logging.LogInfoByCtxf(ctx, "IPv6 is enabled.")
	} else {
		logging.LogInfoByCtxf(ctx, "IPv6 is not enabled.")
	}

	logging.LogInfoByCtxf(ctx, "Evaluate if IPv6 is enabled finished.")

	return enabled, nil
}

// DisableIpV6 disables IPv6 on the local machine.
//
// If options.Persistent is set the change is also written to '/etc/sysctl.d/99-disable-ipv6.conf'
// so it survives reboots. This works on Debian derivates like raspbian and on Arch Linux.
//
// This function requires root privileges.
func DisableIpV6(ctx context.Context, options *osutilsoption.DisableIpV6Options) error {
	if options == nil {
		return tracederrors.TracedErrorNil("options")
	}

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	if err != nil {
		return err
	}

	if !isRoot {
		return tracederrors.TracedError("Disable IPv6 requires root privileges.")
	}

	logging.LogInfoByCtxf(ctx, "Disable IPv6 started.")

	enabled, err := IsIpV6Enabled(ctx)
	if err != nil {
		return err
	}

	if enabled {
		// First the default for new interfaces, then all existing interfaces.
		for _, procPath := range []string{genericlinuxutils.IpV6DisableDefaultProcPath, genericlinuxutils.IpV6DisableAllProcPath} {
			err = os.WriteFile(procPath, []byte("1\n"), 0o644)
			if err != nil {
				return tracederrors.TracedErrorf("Failed to write '1' to '%s': %w", procPath, err)
			}
		}

		logging.LogChangedByCtxf(ctx, "IPv6 disabled at runtime.")
	} else {
		logging.LogInfoByCtxf(ctx, "IPv6 is already disabled at runtime. Skip disabling at runtime.")
	}

	if options.Persistent {
		err = ensureIpV6SysctlFile(ctx)
		if err != nil {
			return err
		}
	}

	logging.LogInfoByCtxf(ctx, "Disable IPv6 finished.")

	return nil
}

// EnableIpV6 enables IPv6 on the local machine.
//
// If options.Persistent is set the sysctl file '/etc/sysctl.d/99-disable-ipv6.conf' (written by DisableIpV6)
// is removed, so IPv6 stays enabled after a reboot.
// Other files which disable IPv6 (e.g. written by hand) are not touched.
//
// An error is returned if the running kernel provides no IPv6 support (e.g. 'ipv6.disable=1' on the kernel command line).
// This can't be changed at runtime.
//
// This function requires root privileges.
func EnableIpV6(ctx context.Context, options *osutilsoption.EnableIpV6Options) error {
	if options == nil {
		return tracederrors.TracedErrorNil("options")
	}

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	if err != nil {
		return err
	}

	if !isRoot {
		return tracederrors.TracedError("Enable IPv6 requires root privileges.")
	}

	logging.LogInfoByCtxf(ctx, "Enable IPv6 started.")

	// First all existing interfaces, then the default for new interfaces.
	for _, procPath := range []string{genericlinuxutils.IpV6DisableAllProcPath, genericlinuxutils.IpV6DisableDefaultProcPath} {
		value, err := readIpV6ProcValue(procPath)
		if err != nil {
			return err
		}

		if strings.TrimSpace(value) == genericlinuxutils.IpV6ProcFileMissing {
			return tracederrors.TracedErrorf(
				"Unable to enable IPv6: '%s' does not exist. The running kernel provides no IPv6 support, e.g. because of 'ipv6.disable=1' on the kernel command line.",
				procPath,
			)
		}

		enabled, err := genericlinuxutils.IsIpV6EnabledByProcValue(value)
		if err != nil {
			return err
		}

		if enabled {
			logging.LogInfoByCtxf(ctx, "'%s' is already '0'. Skip enabling at runtime.", procPath)
			continue
		}

		err = os.WriteFile(procPath, []byte("0\n"), 0o644)
		if err != nil {
			return tracederrors.TracedErrorf("Failed to write '0' to '%s': %w", procPath, err)
		}

		logging.LogChangedByCtxf(ctx, "IPv6 enabled at runtime using '%s'.", procPath)
	}

	if options.Persistent {
		err = removeIpV6SysctlFile(ctx)
		if err != nil {
			return err
		}
	}

	enabled, err := IsIpV6Enabled(ctx)
	if err != nil {
		return err
	}

	if !enabled {
		return tracederrors.TracedError("IPv6 is still not enabled after enabling it.")
	}

	logging.LogInfoByCtxf(ctx, "Enable IPv6 finished.")

	return nil
}

func ensureIpV6SysctlFile(ctx context.Context) error {
	const path = genericlinuxutils.IpV6SysctlFilePath

	desired := genericlinuxutils.GetIpV6SysctlFileContent()

	current, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return tracederrors.TracedErrorf("Failed to read '%s': %w", path, err)
		}
	} else if strings.TrimSpace(string(current)) == strings.TrimSpace(desired) {
		logging.LogInfoByCtxf(ctx, "Persistent IPv6 disable file '%s' is already in place. Skip writing.", path)
		return nil
	}

	err = nativefiles.CreateDirectory(ctx, genericlinuxutils.IpV6SysctlDirectoryPath, &filesoptions.CreateOptions{})
	if err != nil {
		return err
	}

	err = os.WriteFile(path, []byte(desired), 0o644)
	if err != nil {
		return tracederrors.TracedErrorf("Failed to write '%s': %w", path, err)
	}

	logging.LogChangedByCtxf(ctx, "Wrote persistent IPv6 disable file '%s'.", path)

	return nil
}

func removeIpV6SysctlFile(ctx context.Context) error {
	const path = genericlinuxutils.IpV6SysctlFilePath

	exists, err := nativefiles.Exists(ctx, path)
	if err != nil {
		return err
	}

	if !exists {
		logging.LogInfoByCtxf(ctx, "Persistent IPv6 disable file '%s' is already absent. Skip removing.", path)
		return nil
	}

	err = nativefiles.Delete(ctx, path, &filesoptions.DeleteOptions{})
	if err != nil {
		return err
	}

	logging.LogChangedByCtxf(ctx, "Removed persistent IPv6 disable file '%s'.", path)

	return nil
}
