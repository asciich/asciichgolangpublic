package commandexecutorlinuxutils

import (
	"context"
	"fmt"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/commandexecutorfile"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils/genericlinuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/userutils/commandexecutoruserutils"
)

// readIpV6ProcValue returns the content of the given 'disable_ipv6' proc file
// or the 'missing' marker if the file does not exist.
//
// Let the shell decide so we are sure the command was executed and do not rely on exit codes.
func readIpV6ProcValue(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, path string) (string, error) {
	script := fmt.Sprintf(
		"if [ -e '%[1]s' ]; then cat '%[1]s'; else echo '%[2]s'; fi",
		path,
		genericlinuxutils.IpV6ProcFileMissing,
	)

	return commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"sh", "-c", script},
		},
	)
}

// IsIpV6Enabled returns true if IPv6 is enabled on the system reachable through the given commandExecutor.
//
// IPv6 is considered not enabled if the kernel does not provide the IPv6 sysctl settings at all.
//
// No root privileges are required.
func IsIpV6Enabled(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor) (bool, error) {
	if commandExecutor == nil {
		return false, tracederrors.TracedErrorNil("commandExecutor")
	}

	hostDescription, err := commandExecutor.GetHostDescription()
	if err != nil {
		return false, err
	}

	logging.LogInfoByCtxf(ctx, "Evaluate if IPv6 is enabled on '%s' started.", hostDescription)

	stdout, err := readIpV6ProcValue(ctx, commandExecutor, genericlinuxutils.IpV6DisableAllProcPath)
	if err != nil {
		return false, err
	}

	enabled, err := genericlinuxutils.IsIpV6EnabledByProcValue(stdout)
	if err != nil {
		return false, err
	}

	if enabled {
		logging.LogInfoByCtxf(ctx, "IPv6 is enabled on '%s'.", hostDescription)
	} else {
		logging.LogInfoByCtxf(ctx, "IPv6 is not enabled on '%s'.", hostDescription)
	}

	logging.LogInfoByCtxf(ctx, "Evaluate if IPv6 is enabled on '%s' finished.", hostDescription)

	return enabled, nil
}

// DisableIpV6 disables IPv6 on the system reachable through the given commandExecutor.
//
// If options.Persistent is set the change is also written to '/etc/sysctl.d/99-disable-ipv6.conf'
// so it survives reboots. This works on Debian derivates like raspbian and on Arch Linux.
//
// This function requires root privileges on the target machine.
func DisableIpV6(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, options *osutilsoption.DisableIpV6Options) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	if options == nil {
		return tracederrors.TracedErrorNil("options")
	}

	hostDescription, err := commandExecutor.GetHostDescription()
	if err != nil {
		return err
	}

	isRoot, err := commandexecutoruserutils.IsRunningAsRoot(ctx, commandExecutor)
	if err != nil {
		return err
	}

	if !isRoot {
		return tracederrors.TracedErrorf("Disable IPv6 on '%s' requires root privileges.", hostDescription)
	}

	logging.LogInfoByCtxf(ctx, "Disable IPv6 on '%s' started.", hostDescription)

	enabled, err := IsIpV6Enabled(ctx, commandExecutor)
	if err != nil {
		return err
	}

	if enabled {
		_, err = commandExecutor.RunCommand(
			ctx,
			&parameteroptions.RunCommandOptions{
				Command: []string{
					"sysctl",
					"-w",
					genericlinuxutils.IpV6DisableDefaultSysctlKey + "=1",
					genericlinuxutils.IpV6DisableAllSysctlKey + "=1",
				},
			},
		)
		if err != nil {
			return err
		}

		logging.LogChangedByCtxf(ctx, "IPv6 disabled at runtime on '%s'.", hostDescription)
	} else {
		logging.LogInfoByCtxf(ctx, "IPv6 is already disabled at runtime on '%s'. Skip disabling at runtime.", hostDescription)
	}

	if options.Persistent {
		err = ensureIpV6SysctlFile(ctx, commandExecutor, hostDescription)
		if err != nil {
			return err
		}
	}

	logging.LogInfoByCtxf(ctx, "Disable IPv6 on '%s' finished.", hostDescription)

	return nil
}

// ipV6EnableTargets are the proc files and the corresponding sysctl keys changed to enable IPv6.
// First all existing interfaces, then the default for new interfaces.
var ipV6EnableTargets = []struct {
	procPath  string
	sysctlKey string
}{
	{genericlinuxutils.IpV6DisableAllProcPath, genericlinuxutils.IpV6DisableAllSysctlKey},
	{genericlinuxutils.IpV6DisableDefaultProcPath, genericlinuxutils.IpV6DisableDefaultSysctlKey},
}

// EnableIpV6 enables IPv6 on the system reachable through the given commandExecutor.
//
// If options.Persistent is set the sysctl file '/etc/sysctl.d/99-disable-ipv6.conf' (written by DisableIpV6)
// is removed, so IPv6 stays enabled after a reboot.
// Other files which disable IPv6 (e.g. written by hand) are not touched.
//
// An error is returned if the running kernel provides no IPv6 support (e.g. 'ipv6.disable=1' on the kernel command line).
// This can't be changed at runtime.
//
// This function requires root privileges on the target machine.
func EnableIpV6(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, options *osutilsoption.EnableIpV6Options) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	if options == nil {
		return tracederrors.TracedErrorNil("options")
	}

	hostDescription, err := commandExecutor.GetHostDescription()
	if err != nil {
		return err
	}

	isRoot, err := commandexecutoruserutils.IsRunningAsRoot(ctx, commandExecutor)
	if err != nil {
		return err
	}

	if !isRoot {
		return tracederrors.TracedErrorf("Enable IPv6 on '%s' requires root privileges.", hostDescription)
	}

	logging.LogInfoByCtxf(ctx, "Enable IPv6 on '%s' started.", hostDescription)

	for _, target := range ipV6EnableTargets {
		value, err := readIpV6ProcValue(ctx, commandExecutor, target.procPath)
		if err != nil {
			return err
		}

		if strings.TrimSpace(value) == genericlinuxutils.IpV6ProcFileMissing {
			return tracederrors.TracedErrorf(
				"Unable to enable IPv6 on '%s': '%s' does not exist. The running kernel provides no IPv6 support, e.g. because of 'ipv6.disable=1' on the kernel command line.",
				hostDescription,
				target.procPath,
			)
		}

		enabled, err := genericlinuxutils.IsIpV6EnabledByProcValue(value)
		if err != nil {
			return err
		}

		if enabled {
			logging.LogInfoByCtxf(ctx, "'%s' is already '0' on '%s'. Skip enabling at runtime.", target.procPath, hostDescription)
			continue
		}

		_, err = commandExecutor.RunCommand(
			ctx,
			&parameteroptions.RunCommandOptions{
				Command: []string{"sysctl", "-w", target.sysctlKey + "=0"},
			},
		)
		if err != nil {
			return err
		}

		logging.LogChangedByCtxf(ctx, "IPv6 enabled at runtime on '%s' using '%s'.", hostDescription, target.sysctlKey)
	}

	if options.Persistent {
		err = removeIpV6SysctlFile(ctx, commandExecutor, hostDescription)
		if err != nil {
			return err
		}
	}

	enabled, err := IsIpV6Enabled(ctx, commandExecutor)
	if err != nil {
		return err
	}

	if !enabled {
		return tracederrors.TracedErrorf("IPv6 is still not enabled on '%s' after enabling it.", hostDescription)
	}

	logging.LogInfoByCtxf(ctx, "Enable IPv6 on '%s' finished.", hostDescription)

	return nil
}

func ensureIpV6SysctlFile(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, hostDescription string) error {
	const path = genericlinuxutils.IpV6SysctlFilePath

	desired := genericlinuxutils.GetIpV6SysctlFileContent()

	// The first line of stdout tells if the file exists, the rest is the file content.
	script := fmt.Sprintf("if [ -f '%[1]s' ]; then echo yes; cat '%[1]s'; else echo no; fi", path)

	stdout, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"sh", "-c", script},
		},
	)
	if err != nil {
		return err
	}

	state, current, _ := strings.Cut(stdout, "\n")
	state = strings.TrimSpace(state)

	switch state {
	case "yes":
		if strings.TrimSpace(current) == strings.TrimSpace(desired) {
			logging.LogInfoByCtxf(ctx, "Persistent IPv6 disable file '%s' is already in place on '%s'. Skip writing.", path, hostDescription)
			return nil
		}
	case "no":
		// File is absent and has to be written.
	default:
		return tracederrors.TracedErrorf("Unexpected output while checking if '%s' exists on '%s': '%s'", path, hostDescription, state)
	}

	err = commandexecutorfile.CreateDirectory(ctx, commandExecutor, genericlinuxutils.IpV6SysctlDirectoryPath, &filesoptions.CreateOptions{})
	if err != nil {
		return err
	}

	err = commandexecutorfile.WriteBytes(ctx, commandExecutor, path, []byte(desired), &filesoptions.WriteOptions{})
	if err != nil {
		return err
	}

	logging.LogChangedByCtxf(ctx, "Wrote persistent IPv6 disable file '%s' on '%s'.", path, hostDescription)

	return nil
}

func removeIpV6SysctlFile(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, hostDescription string) error {
	const path = genericlinuxutils.IpV6SysctlFilePath

	script := fmt.Sprintf("if [ -e '%s' ]; then echo yes; else echo no; fi", path)

	stdout, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"sh", "-c", script},
		},
	)
	if err != nil {
		return err
	}

	state := strings.TrimSpace(stdout)

	switch state {
	case "no":
		logging.LogInfoByCtxf(ctx, "Persistent IPv6 disable file '%s' is already absent on '%s'. Skip removing.", path, hostDescription)
		return nil
	case "yes":
		err = commandexecutorfile.Delete(ctx, commandExecutor, path, &filesoptions.DeleteOptions{})
		if err != nil {
			return err
		}

		logging.LogChangedByCtxf(ctx, "Removed persistent IPv6 disable file '%s' on '%s'.", path, hostDescription)

		return nil
	default:
		return tracederrors.TracedErrorf("Unexpected output while checking if '%s' exists on '%s': '%s'", path, hostDescription, state)
	}
}
