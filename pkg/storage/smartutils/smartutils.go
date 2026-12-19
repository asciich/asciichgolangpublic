package smartutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/nativesmartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

// ErrSmartNotSupported is returned if the device does not provide SMART data.
var ErrSmartNotSupported = smartutilsgeneric.ErrSmartNotSupported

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
func IsDeviceOk(ctx context.Context, device string, thresholds *smartutilsoptions.CheckThresholds) (bool, error) {
	return nativesmartutils.IsDeviceOk(ctx, device, thresholds)
}

// Reads all SMART data of the given device.
//
// Usually root privileges are required to read the SMART data.
func ReadSmart(ctx context.Context, device string) (*smartutilsgeneric.SmartData, error) {
	return nativesmartutils.ReadSmart(ctx, device)
}

// Returns the sorted names (e.g. 'nvme0n1' and 'sda') of the physical devices listed in /sys/block.
func ListPhysicalDeviceNames(ctx context.Context) ([]string, error) {
	return nativesmartutils.ListPhysicalDeviceNames(ctx)
}

// Runs a webserver exporting the SMART data of the given devices as Prometheus metrics.
//
// Blocks until the context is cancelled.
//
// Usually root privileges are required to read the SMART data.
func ExportForPrometheus(ctx context.Context, devices []string, options *smartutilsoptions.PrometheusExportOptions) error {
	return nativesmartutils.ExportForPrometheus(ctx, devices, options)
}

// Same as ExportForPrometheus but all physical devices listed in /sys/block are added automatically.
//
// Blocks until the context is cancelled.
//
// Usually root privileges are required to read the SMART data.
func ExportAllForPrometheus(ctx context.Context, options *smartutilsoptions.PrometheusExportOptions) error {
	return nativesmartutils.ExportAllForPrometheus(ctx, options)
}
