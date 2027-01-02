package generatecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

var addressFlagNames = []string{"name", "street", "house-number", "postal-code", "town", "country"}

// Adds the flags of a structured address. The flag names are prefixed by the role (e.g. 'creditor').
func addAddressFlags(cmd *cobra.Command, role string) {
	cmd.Flags().String(role+"-name", "", "Name of the "+role)
	cmd.Flags().String(role+"-street", "", "Street of the "+role)
	cmd.Flags().String(role+"-house-number", "", "House number of the "+role)
	cmd.Flags().String(role+"-postal-code", "", "Postal code of the "+role)
	cmd.Flags().String(role+"-town", "", "Town of the "+role)
	cmd.Flags().String(role+"-country", "CH", "Country of the "+role+" as two letter ISO 3166-1 code")
}

// Reads the address flags added by addAddressFlags.
func getAddressByFlags(cmd *cobra.Command, role string) *qrcodeutils.SwissQRBillAddress {
	return &qrcodeutils.SwissQRBillAddress{
		Name:        mustutils.Must(cmd.Flags().GetString(role + "-name")),
		Street:      mustutils.Must(cmd.Flags().GetString(role + "-street")),
		HouseNumber: mustutils.Must(cmd.Flags().GetString(role + "-house-number")),
		PostalCode:  mustutils.Must(cmd.Flags().GetString(role + "-postal-code")),
		Town:        mustutils.Must(cmd.Flags().GetString(role + "-town")),
		Country:     mustutils.Must(cmd.Flags().GetString(role + "-country")),
	}
}

// Returns true if at least one flag of the address was set by the user.
func isAddressSetByFlags(cmd *cobra.Command, role string) bool {
	for _, name := range addressFlagNames {
		if cmd.Flags().Changed(role + "-" + name) {
			return true
		}
	}

	return false
}

func NewSwissQrBillCmd() *cobra.Command {
	const short = "Generate the QR code of a Swiss QR-bill."

	cmd := &cobra.Command{
		Use:   "swiss-qr-bill",
		Short: short,
		Long: short + `

Only the QR code is generated. It is not the complete payment part.
The debtor is optional. It is added as soon as one of the --debtor-* flags is set.
An amount of 0 (default) leaves the amount open.

Usage:
    ` + os.Args[0] + ` barcode qrcode generate swiss-qr-bill --iban <iban> --creditor-name <name> --creditor-postal-code <code> --creditor-town <town> [flags]

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate swiss-qr-bill \
        --iban "CH44 3199 9123 0008 8901 2" \
        --creditor-name "Robert Schneider AG" --creditor-street "Rue du Lac" --creditor-house-number 1268 \
        --creditor-postal-code 2501 --creditor-town Biel \
        --amount 1949.75 --reference-type QRR --reference "21 00000 00003 13947 14300 09017" \
        --message "Order of 15 June 2020"
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			bill := &qrcodeutils.SwissQRBill{
				IBAN:                  mustutils.Must(cmd.Flags().GetString("iban")),
				Creditor:              *getAddressByFlags(cmd, "creditor"),
				Amount:                mustutils.Must(cmd.Flags().GetFloat64("amount")),
				Currency:              mustutils.Must(cmd.Flags().GetString("currency")),
				ReferenceType:         mustutils.Must(cmd.Flags().GetString("reference-type")),
				Reference:             mustutils.Must(cmd.Flags().GetString("reference")),
				AdditionalInformation: mustutils.Must(cmd.Flags().GetString("message")),
			}

			if isAddressSetByFlags(cmd, "debtor") {
				bill.Debtor = getAddressByFlags(cmd, "debtor")
			}

			code := mustutils.Must(qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill))

			fmt.Println(code)
		},
	}

	cmd.Flags().String("iban", "", "IBAN or QR-IBAN of the creditor (CH or LI)")
	addAddressFlags(cmd, "creditor")
	addAddressFlags(cmd, "debtor")
	cmd.Flags().Float64("amount", 0, "Amount of the payment. 0 leaves the amount open.")
	cmd.Flags().String("currency", qrcodeutils.SwissQRBillCurrencyCHF, "Currency: 'CHF' or 'EUR'")
	cmd.Flags().String("reference-type", qrcodeutils.SwissQRBillReferenceTypeNON, "Reference type: 'QRR' (needs a QR-IBAN), 'SCOR' or 'NON'")
	cmd.Flags().String("reference", "", "QR reference (27 digits) for 'QRR' or creditor reference ('RF...') for 'SCOR'")
	cmd.Flags().String("message", "", "Additional information (unstructured message), max. 140 characters")

	mustutils.Must0(cmd.MarkFlagRequired("iban"))
	mustutils.Must0(cmd.MarkFlagRequired("creditor-name"))
	mustutils.Must0(cmd.MarkFlagRequired("creditor-postal-code"))
	mustutils.Must0(cmd.MarkFlagRequired("creditor-town"))

	return cmd
}
