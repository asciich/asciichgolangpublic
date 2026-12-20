package commandexecutorsmartutils

import (
	"context"
	"regexp"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Printed by the shell script if the device does not exist on the machine the command is executed on.
const deviceNotFoundMarker = "SMARTUTILS_DEVICE_NOT_FOUND"

// The minimal interface of a command executor needed to read the SMART data.
type CommandExecutor interface {
	RunCommandAndGetStdoutAsString(ctx context.Context, options *parameteroptions.RunCommandOptions) (string, error)
}

var devicePathRegexp = regexp.MustCompile(`^/dev/[A-Za-z0-9][A-Za-z0-9._/-]*$`)

// Validates the device path. Device names must be full paths like '/dev/sda' or '/dev/nvme0n1'.
func CheckDevicePath(device string) error {
	if device == "" {
		return tracederrors.TracedErrorEmptyString("device")
	}

	if strings.Contains(device, "..") || !devicePathRegexp.MatchString(device) {
		return tracederrors.TracedErrorf("Invalid device '%s'. Expected a full device path like '/dev/sda'.", device)
	}

	return nil
}

// Reads all SMART data of the given device.
//
// smartctl returns a non-zero exit code bitmask if the disk has problems. The JSON output is parsed anyway.
// Only if there is no valid JSON an error is returned.
//
// If the device does not exist an error is returned which is NOT ErrSmartNotSupported.
//
// Usually root privileges are required to read the SMART data.
func ReadSmart(ctx context.Context, commandExecutor CommandExecutor, device string) (*smartutilsgeneric.SmartData, error) {
	if commandExecutor == nil {
		return nil, tracederrors.TracedErrorNil("commandExecutor")
	}

	err := CheckDevicePath(device)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Read SMART data of device '%s' started.", device)

	// The device is handed over as positional argument. It is never part of the shell script.
	// The existence of the device is checked first and reported by a marker instead of relying on exit codes.
	// 'exit 0' hides the exit code bitmask of smartctl. A missing smartctl results in an empty output which is detected by the parser.
	script := `if [ -e "$1" ]; then smartctl --json --all "$1"; else echo ` + deviceNotFoundMarker + `; fi; exit 0`

	stdout, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"sh", "-c", script, "sh", device},
		},
	)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to run smartctl for device '%s': %w", device, err)
	}

	if strings.TrimSpace(stdout) == deviceNotFoundMarker {
		return nil, tracederrors.TracedErrorf("Device '%s' does not exist.", device)
	}

	ret, err := smartutilsgeneric.ParseSmartctlJson(device, stdout)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Read SMART data of device '%s' finished. Protocol='%s'.", device, ret.Protocol)

	return ret, nil
}

// Checks if the device is healthy based on its SMART values.
//
// Returns:
//   - (true, nil): all checks passed.
//   - (false, nil): the device did not pass at least one check.
//   - (false, err): an evaluation error happened.
//
// If thresholds is nil or empty the defaults are used.
//
// Usually root privileges are required to read the SMART data.
func IsDeviceOk(ctx context.Context, commandExecutor CommandExecutor, device string, thresholds *smartutilsoptions.CheckThresholds) (bool, error) {
	data, err := ReadSmart(ctx, commandExecutor, device)
	if err != nil {
		return false, err
	}

	ret, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, thresholds)
	if err != nil {
		return false, err
	}

	return ret, nil
}
