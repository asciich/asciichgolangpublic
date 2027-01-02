package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewTextCmd() *cobra.Command {
	const short = "Generate a QR code containing plain text."

	cmd := &cobra.Command{
		Use:   "text <text>",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` barcode qrcode generate text <text>

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate text "Hello world"
`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			code := mustutils.Must(qrcodeutils.GenerateTerminalTextCode(ctx, args[0]))

			fmt.Println(code)
		},
	}

	return cmd
}
