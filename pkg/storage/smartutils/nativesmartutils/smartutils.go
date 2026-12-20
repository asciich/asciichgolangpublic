package nativesmartutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/commandexecutorsmartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

// Reads all SMART data of the given device on localhost.
//
// Usually root privileges are required to read the SMART data.
func ReadSmart(ctx context.Context, device string) (*smartutilsgeneric.SmartData, error) {
	return commandexecutorsmartutils.ReadSmart(ctx, commandexecutorexecoo.Exec(), device)
}

// Checks if the device on localhost is healthy based on its SMART values.
//
// Returns:
//   - (true, nil): all checks passed.
//   - (false, nil): the device did not pass at least one check.
//   - (false, err): an evaluation error happened.
//
// If thresholds is nil or empty the defaults are used.
//
// Usually root privileges are required to read the SMART data.
func IsDeviceOk(ctx context.Context, device string, thresholds *smartutilsoptions.CheckThresholds) (bool, error) {
	return commandexecutorsmartutils.IsDeviceOk(ctx, commandexecutorexecoo.Exec(), device, thresholds)
}
