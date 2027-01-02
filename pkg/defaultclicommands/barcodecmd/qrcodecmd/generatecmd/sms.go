package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewSmsCmd() *cobra.Command {
	const short = "Generate a QR code which prepares an SMS."

	cmd := &cobra.Command{
		Use:   "sms",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` barcode qrcode generate sms --number <number> [--message <message>]

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate sms --number "+41 79 123 45 67" --message Hello
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			number := mustutils.Must(cmd.Flags().GetString("number"))
			message := mustutils.Must(cmd.Flags().GetString("message"))

			code := mustutils.Must(qrcodeutils.GenerateTerminalSMSCode(ctx, number, message))

			fmt.Println(code)
		},
	}

	cmd.Flags().String("number", "", "Phone number of the recipient")
	cmd.Flags().String("message", "", "Message of the SMS")

	mustutils.Must0(cmd.MarkFlagRequired("number"))

	return cmd
}
