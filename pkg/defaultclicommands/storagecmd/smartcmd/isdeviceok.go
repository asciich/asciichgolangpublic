package smartcmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
)

func NewIsDeviceOkCmd() *cobra.Command {
	const short = "Check if a device passes the SMART health checks."

	cmd := &cobra.Command{
		Use:   "is-device-ok",
		Short: short,
		Long: short + `

The exit code is 0 if the device passed all checks.
The exit code is not 0 if the device did not pass or the check could not be evaluated.
Run with the verbose flag to see which checks failed.

Usually root privileges are required to read the SMART data.

Usage:
    ` + os.Args[0] + ` storage smart is-device-ok <device> [flags]

Usage example:
    ` + os.Args[0] + ` storage smart is-device-ok /dev/sda
    ` + os.Args[0] + ` storage smart is-device-ok /dev/nvme0n1 --max-temperature-celsius 60
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 1 {
				logging.LogFatal("Please specify exactly one device, e.g. '/dev/sda'.")
			}

			device := args[0]

			ok := mustutils.Must(smartutils.IsDeviceOk(ctx, device, getCheckThresholds(cmd)))
			if !ok {
				logging.LogFatal(fmt.Sprintf("Device '%s' did not pass the SMART health checks.", device))
			}

			logging.LogGoodByCtxf(ctx, "Device '%s' passed all SMART health checks.", device)
		},
	}

	addCheckThresholdFlags(cmd)

	return cmd
}
