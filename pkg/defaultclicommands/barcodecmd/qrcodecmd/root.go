package qrcodecmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/barcodecmd/qrcodecmd/generatecmd"
)

func NewQrCodeCmd() *cobra.Command {
	const short = "QR-Code related commands"

	cmd := &cobra.Command{
		Use:   "qrcode",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` barcode qrcode <generate> [flags]
`,
	}

	cmd.AddCommand(
		generatecmd.NewGenerateCmd(),
	)

	return cmd
}
