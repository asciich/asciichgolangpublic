package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewEmailCmd() *cobra.Command {
	const short = "Generate a QR code which opens a new email."

	cmd := &cobra.Command{
		Use:   "email",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` barcode qrcode generate email --address <address> [--subject <subject>] [--body <body>]

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate email --address john@example.com --subject Hello --body "Nice to meet you."
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			address := mustutils.Must(cmd.Flags().GetString("address"))
			subject := mustutils.Must(cmd.Flags().GetString("subject"))
			body := mustutils.Must(cmd.Flags().GetString("body"))

			code := mustutils.Must(qrcodeutils.GenerateTerminalEmailCode(ctx, address, subject, body))

			fmt.Println(code)
		},
	}

	cmd.Flags().String("address", "", "Email address of the recipient")
	cmd.Flags().String("subject", "", "Subject of the email")
	cmd.Flags().String("body", "", "Body of the email")

	mustutils.Must0(cmd.MarkFlagRequired("address"))

	return cmd
}
