package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

func NewUrlCmd() *cobra.Command {
	const short = "Generate a QR code containing a URL. A missing scheme defaults to 'https'."

	cmd := &cobra.Command{
		Use:   "url <url>",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` barcode qrcode generate url <url>

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate url https://example.com
`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			parsedUrl := mustutils.Must(urlsutils.ParseUrlAsString(ctx, args[0], qrcodeutils.GetUrlParseOptions()))

			code := mustutils.Must(qrcodeutils.GenerateTerminalURLCode(ctx, parsedUrl))

			fmt.Println(code)
		},
	}

	return cmd
}
