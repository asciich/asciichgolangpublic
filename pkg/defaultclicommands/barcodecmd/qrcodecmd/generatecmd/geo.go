package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewGeoCmd() *cobra.Command {
	const short = "Generate a QR code pointing to a geographic location."

	cmd := &cobra.Command{
		Use:   "geo",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` barcode qrcode generate geo --latitude <latitude> --longitude <longitude>

Usage example (Bundeshaus in Bern):
    ` + os.Args[0] + ` barcode qrcode generate geo --latitude 46.9466 --longitude 7.4444
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			latitude := mustutils.Must(cmd.Flags().GetFloat64("latitude"))
			longitude := mustutils.Must(cmd.Flags().GetFloat64("longitude"))

			code := mustutils.Must(qrcodeutils.GenerateTerminalGeoCode(ctx, latitude, longitude))

			fmt.Println(code)
		},
	}

	cmd.Flags().Float64("latitude", 0, "Latitude in decimal degrees (-90 to 90)")
	cmd.Flags().Float64("longitude", 0, "Longitude in decimal degrees (-180 to 180)")

	mustutils.Must0(cmd.MarkFlagRequired("latitude"))
	mustutils.Must0(cmd.MarkFlagRequired("longitude"))

	return cmd
}
