package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate the QR code of a Swiss QR-bill with a QR-IBAN and a QR reference.
func ExampleGenerateTerminalSwissQRBillCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, &qrcodeutils.SwissQRBill{
		IBAN: "CH44 3199 9123 0008 8901 2",
		Creditor: qrcodeutils.SwissQRBillAddress{
			Name:        "Robert Schneider AG",
			Street:      "Rue du Lac",
			HouseNumber: "1268",
			PostalCode:  "2501",
			Town:        "Biel",
			Country:     "CH",
		},
		Amount:                1949.75,
		Currency:              qrcodeutils.SwissQRBillCurrencyCHF,
		ReferenceType:         qrcodeutils.SwissQRBillReferenceTypeQRR,
		Reference:             "21 00000 00003 13947 14300 09017",
		AdditionalInformation: "Order of 15 June 2020",
	}))

	fmt.Println(code)
}
