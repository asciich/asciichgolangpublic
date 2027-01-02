package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewPhoneCmd() *cobra.Command {
	const short = "Generate a QR code which starts a phone call."

	cmd := &cobra.Command{
		Use:   "phone <number>",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` barcode qrcode generate phone <number>

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate phone "+41 79 123 45 67"
`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			code := mustutils.Must(qrcodeutils.GenerateTerminalPhoneCode(ctx, args[0]))

			fmt.Println(code)
		},
	}

	return cmd
}
