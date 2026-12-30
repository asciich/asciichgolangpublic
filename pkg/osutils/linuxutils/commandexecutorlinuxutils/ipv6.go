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

	// Let the shell decide so we are sure the command was executed and do not rely on exit codes.
	script := fmt.Sprintf(
		"if [ -e '%[1]s' ]; then cat '%[1]s'; else echo '%[2]s'; fi",
		genericlinuxutils.IpV6DisableAllProcPath,
		genericlinuxutils.IpV6ProcFileMissing,
	)

	stdout, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"sh", "-c", script},
		},
	)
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
