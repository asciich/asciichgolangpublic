package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewWifiCmd() *cobra.Command {
	const short = "Generate a QR code with Wi-Fi credentials."

	cmd := &cobra.Command{
		Use:   "wifi",
		Short: short,
		Long: short + `

Phones can join the Wi-Fi network by scanning the QR code.

Usage:
    ` + os.Args[0] + ` barcode qrcode generate wifi --ssid <ssid> [--password <password>] [--encryption <WPA|WEP|nopass>] [--hidden]

Usage examples:
    ` + os.Args[0] + ` barcode qrcode generate wifi --ssid MyWifi --password secret
    ` + os.Args[0] + ` barcode qrcode generate wifi --ssid Guest --encryption nopass
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			ssid := mustutils.Must(cmd.Flags().GetString("ssid"))
			password := mustutils.Must(cmd.Flags().GetString("password"))
			encryption := mustutils.Must(cmd.Flags().GetString("encryption"))
			hidden := mustutils.Must(cmd.Flags().GetBool("hidden"))

			code := mustutils.Must(qrcodeutils.GenerateTerminalWiFiCode(ctx, ssid, password, encryption, hidden))

			fmt.Println(code)
		},
	}

	cmd.Flags().String("ssid", "", "Name (SSID) of the Wi-Fi network")
	cmd.Flags().String("password", "", "Password of the Wi-Fi network. Required for 'WPA' and 'WEP', not allowed for 'nopass'.")
	cmd.Flags().String("encryption", qrcodeutils.WiFiEncryptionWPA, "Encryption of the Wi-Fi network: 'WPA', 'WEP' or 'nopass'")
	cmd.Flags().Bool("hidden", false, "The Wi-Fi network is hidden")

	mustutils.Must0(cmd.MarkFlagRequired("ssid"))

	return cmd
}
