package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewMecardCmd() *cobra.Command {
	const short = "Generate a QR code containing a compact MeCard contact."

	cmd := &cobra.Command{
		Use:   "mecard",
		Short: short,
		Long: short + `

At least --first-name or --last-name is required. MeCard has no title field, --title is ignored.

Usage:
    ` + os.Args[0] + ` barcode qrcode generate mecard [--first-name <name>] [--last-name <name>] [flags]

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate mecard --first-name John --last-name Doe --phone "+41 79 123 45 67"
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			contact := getContactByFlags(ctx, cmd)

			code := mustutils.Must(qrcodeutils.GenerateTerminalMeCardCode(ctx, contact))

			fmt.Println(code)
		},
	}

	addContactFlags(cmd)

	return cmd
}
