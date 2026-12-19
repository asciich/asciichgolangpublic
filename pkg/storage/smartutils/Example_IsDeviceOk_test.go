package smartutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

func ExampleIsDeviceOk() {
	ctx := context.Background()

	// Check a device with the default thresholds.
	// Usually root privileges are required.
	ok := mustutils.Must(smartutils.IsDeviceOk(ctx, "/dev/sda", nil))
	fmt.Printf("Device is ok with default thresholds: %t\n", ok)

	// The thresholds are configurable.
	// Fields which are not set use the default.
	maxTemperature := 60
	ok = mustutils.Must(smartutils.IsDeviceOk(ctx, "/dev/sda", &smartutilsoptions.CheckThresholds{
		MaxTemperatureCelsius: &maxTemperature,
	}))
	fmt.Printf("Device is ok with custom thresholds: %t\n", ok)
}
