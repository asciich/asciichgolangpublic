package smartutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
)

func ExampleReadSmart() {
	ctx := context.Background()

	// Read all SMART data of a device.
	// Usually root privileges are required.
	data := mustutils.Must(smartutils.ReadSmart(ctx, "/dev/nvme0n1"))

	fmt.Printf("Model: %s\n", data.ModelName)
	fmt.Printf("Protocol: %s\n", data.Protocol)
	fmt.Printf("Overall health passed: %t\n", data.OverallHealthPassed)

	// Values which are not reported by the device are nil.
	if data.TemperatureCelsius != nil {
		fmt.Printf("Temperature: %d C\n", *data.TemperatureCelsius)
	}
}
