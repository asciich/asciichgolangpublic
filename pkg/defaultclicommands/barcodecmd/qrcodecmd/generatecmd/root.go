package generatecmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewGenerateCmd() *cobra.Command {
	const short = "Generate QR codes and print them to the terminal."

	cmd := &cobra.Command{
		Use:   "generate",
		Short: short,
		Long: short + `

The QR codes are printed to the terminal. Other outputs are not supported yet.

Usage:
    ` + os.Args[0] + ` barcode qrcode generate <text|url|email|phone|sms|wifi|vcard|mecard|geo|event|swiss-qr-bill> [flags]
`,
	}

	cmd.AddCommand(
		NewTextCmd(),
		NewUrlCmd(),
		NewEmailCmd(),
		NewPhoneCmd(),
		NewSmsCmd(),
		NewWifiCmd(),
		NewVcardCmd(),
		NewMecardCmd(),
		NewGeoCmd(),
		NewEventCmd(),
		NewSwissQrBillCmd(),
	)

	return cmd
}
