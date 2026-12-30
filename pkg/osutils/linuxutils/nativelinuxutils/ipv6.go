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

// IsIpV6Enabled returns true if IPv6 is enabled on the local machine.
//
// IPv6 is considered not enabled if the kernel does not provide the IPv6 sysctl settings at all.
//
// No root privileges are required.
func IsIpV6Enabled(ctx context.Context) (bool, error) {
	logging.LogInfoByCtxf(ctx, "Evaluate if IPv6 is enabled started.")

	value := genericlinuxutils.IpV6ProcFileMissing

	content, err := os.ReadFile(genericlinuxutils.IpV6DisableAllProcPath)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			return false, tracederrors.TracedErrorf("Failed to read '%s': %w", genericlinuxutils.IpV6DisableAllProcPath, err)
		}
	} else {
		value = string(content)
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
