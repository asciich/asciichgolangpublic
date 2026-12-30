package ipv6cmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
)

func NewEnableCmd() *cobra.Command {
	const short = "Enable IPv6. With --persistent the change survives a reboot."

	cmd := &cobra.Command{
		Use:   "enable",
		Short: short,
		Long: short + `

Enables IPv6 on the whole host (all existing and all future network interfaces):
    - running: 'net.ipv6.conf.all.disable_ipv6' and 'net.ipv6.conf.default.disable_ipv6' are set to 0.
      No reboot is needed.
    - persistent (only with --persistent): The file '/etc/sysctl.d/99-disable-ipv6.conf'
      written by 'disable --persistent' is removed, so IPv6 stays enabled after a reboot.
      Without --persistent the file is kept and IPv6 is disabled again after the next reboot.
      Other files which disable IPv6 (e.g. written by hand) are not touched.

Works on Debian derivates like raspbian and on Arch Linux.

The command is idempotent: If IPv6 is already enabled (and the file is absent) nothing is changed.

Fails if the running kernel has no IPv6 support (e.g. 'ipv6.disable=1' on the kernel command line).

Requires root privileges and only works on Linux.

Usage:
    ` + os.Args[0] + ` network ipv6 enable [--persistent]

Example:
    ` + os.Args[0] + ` network ipv6 enable --persistent

Validate:
    ` + os.Args[0] + ` network ipv6 is-enabled
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			persistent := mustutils.Must(cmd.Flags().GetBool("persistent"))

			mustutils.Must0(
				linuxutils.EnableIpV6(ctx, &osutilsoption.EnableIpV6Options{Persistent: persistent}),
			)

			if persistent {
				logging.LogGoodByCtxf(ctx, "IPv6 enabled persistently.")
			} else {
				logging.LogGoodByCtxf(ctx, "IPv6 enabled until the next reboot.")
			}
		},
	}

	cmd.Flags().Bool("persistent", false, "Make the change persistent by removing the persistent disable configuration, so IPv6 stays enabled after a reboot.")

	return cmd
}
