package smartcmd

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
)

func NewExportCmd() *cobra.Command {
	const short = "Export the SMART data of storage devices as Prometheus metrics."

	cmd := &cobra.Command{
		Use:   "export",
		Short: short,
		Long: short + `

Specify either --device (one or more times) or --all:
    --device <device>  Export only the given devices.
    --all              Export all physical devices. The devices are discovered by listing /sys/block
                       and the list is re-evaluated on every refresh. Devices which do not support SMART are skipped.

Runs a webserver until the process is stopped (Ctrl+C or SIGTERM).
The data is read once at startup and then refreshed in the background.
Scrapes always return the cached values and never run smartctl.

Usually root privileges are required to read the SMART data.

Usage:
    ` + os.Args[0] + ` storage smart export <--device <device> [--device <device> ...] | --all> [flags]

Usage example:
    ` + os.Args[0] + ` storage smart export --all
    ` + os.Args[0] + ` storage smart export --device /dev/sda --device /dev/nvme0n1
    ` + os.Args[0] + ` storage smart export --all --port 9100 --metrics-path /smart --refresh-interval 5m --max-temperature-celsius 60
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			all := mustutils.Must(cmd.Flags().GetBool("all"))
			devices := mustutils.Must(cmd.Flags().GetStringSlice("device"))

			if all && len(devices) > 0 {
				logging.LogFatal("The flags '--all' and '--device' can not be used together.")
			}

			if !all && len(devices) == 0 {
				logging.LogFatal("Please specify either '--all' or at least one '--device'.")
			}

			options := getPrometheusExportOptions(cmd)

			ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			if all {
				mustutils.Must0(smartutils.ExportAllForPrometheus(ctx, options))
			} else {
				mustutils.Must0(smartutils.ExportForPrometheus(ctx, devices, options))
			}

			logging.LogGoodByCtxf(ctx, "SMART Prometheus export stopped.")
		},
	}

	cmd.Flags().StringSlice("device", []string{}, "Full path of a device to export, e.g. '/dev/sda'. Can be used multiple times. Can not be combined with '--all'.")
	cmd.Flags().Bool("all", false, "Export all physical devices listed in /sys/block. Can not be combined with '--device'.")

	addPrometheusExportFlags(cmd)

	return cmd
}
