package smartcmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
)

func NewReadCmd() *cobra.Command {
	const short = "Read the SMART data of a device and print it as JSON."

	cmd := &cobra.Command{
		Use:   "read",
		Short: short,
		Long: short + `

Values which are not reported by the device are printed as null.

Usually root privileges are required to read the SMART data.

Usage:
    ` + os.Args[0] + ` storage smart read <device>

Usage example:
    ` + os.Args[0] + ` storage smart read /dev/nvme0n1
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 1 {
				logging.LogFatal("Please specify exactly one device, e.g. '/dev/sda'.")
			}

			data := mustutils.Must(smartutils.ReadSmart(ctx, args[0]))

			jsonBytes := mustutils.Must(json.MarshalIndent(data, "", "  "))

			fmt.Println(string(jsonBytes))
		},
	}

	return cmd
}
