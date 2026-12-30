package ipv6cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
)

func NewIsEnabledCmd() *cobra.Command {
	const short = "Check if IPv6 is enabled. Prints 'true' if IPv6 is enabled, 'false' otherwise."

	cmd := &cobra.Command{
		Use:   "is-enabled",
		Short: short,
		Long: short + `

IPv6 is considered enabled if the kernel setting 'net.ipv6.conf.all.disable_ipv6' is '0'.
If the kernel provides no IPv6 settings at all, IPv6 is not enabled.

Only 'true' or 'false' is printed to stdout.
A non zero exit code indicates an error during the check.

Does not require root privileges. Only works on Linux.

Usage:
    ` + os.Args[0] + ` network ipv6 is-enabled

Example:
    ` + os.Args[0] + ` network ipv6 is-enabled
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			enabled := mustutils.Must(linuxutils.IsIpV6Enabled(ctx))

			fmt.Println(enabled)
		},
	}

	return cmd
}
