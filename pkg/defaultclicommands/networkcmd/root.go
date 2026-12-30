package networkcmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/dnscmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/ipv6cmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/networkcardcmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/publicipscmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/routercmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/tcpcmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/vpncmd"
)

func NewNetworkCmd() *cobra.Command {
	const short = "Network related commands."

	cmd := &cobra.Command{
		Use:   "network",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` network network`,
	}

	cmd.AddCommand(
		dnscmd.NewDnsCmd(),
		ipv6cmd.NewIpv6Cmd(),
		networkcardcmd.NewNetworkCardCmd(),
		publicipscmd.NewPublicIpsCmd(),
		routercmd.NewRouterCmd(),
		tcpcmd.NewTcpCmd(),
		vpncmd.NewVpnCmd(),
	)

	return cmd
}
