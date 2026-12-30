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

func NewDisableCmd() *cobra.Command {
	const short = "Disable IPv6. With --persistent the change survives a reboot."

	cmd := &cobra.Command{
		Use:   "disable",
		Short: short,
		Long: short + `

Disables IPv6 on the whole host (all existing and all future network interfaces):
    - running: 'net.ipv6.conf.all.disable_ipv6' and 'net.ipv6.conf.default.disable_ipv6' are set to 1.
      No reboot is needed.
    - persistent (only with --persistent): The settings are also written to
      '/etc/sysctl.d/99-disable-ipv6.conf', so IPv6 stays disabled after a reboot.
      Without --persistent IPv6 is enabled again after the next reboot.

Works on Debian derivates like raspbian and on Arch Linux.

The command is idempotent: If IPv6 is already disabled (and the file is up to date) nothing is changed.

Requires root privileges and only works on Linux.

Usage:
    ` + os.Args[0] + ` network ipv6 disable [--persistent]

Example:
    ` + os.Args[0] + ` network ipv6 disable --persistent

Validate:
    ` + os.Args[0] + ` network ipv6 is-enabled
`,
		Args: cobra.NoArgs,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			persistent := mustutils.Must(cmd.Flags().GetBool("persistent"))

			mustutils.Must0(
				linuxutils.DisableIpV6(ctx, &osutilsoption.DisableIpV6Options{Persistent: persistent}),
			)

			if persistent {
				logging.LogGoodByCtxf(ctx, "IPv6 disabled persistently.")
			} else {
				logging.LogGoodByCtxf(ctx, "IPv6 disabled until the next reboot.")
			}
		},
	}

	cmd.Flags().Bool("persistent", false, "Make the change persistent so IPv6 stays disabled after a reboot.")

	return cmd
}
