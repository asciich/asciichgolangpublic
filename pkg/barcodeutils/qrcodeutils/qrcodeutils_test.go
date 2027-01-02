package qrcodeutils_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
)

func validSwissQRBill() *qrcodeutils.SwissQRBill {
	return &qrcodeutils.SwissQRBill{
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
		Currency:              "CHF",
		ReferenceType:         qrcodeutils.SwissQRBillReferenceTypeQRR,
		Reference:             "21 00000 00003 13947 14300 09017",
		AdditionalInformation: "Order of 15 June 2020",
	}
}

func Test_GenerateTerminalCode_ValidInput(t *testing.T) {
	ctx := context.Background()
	contact := &qrcodeutils.Contact{FirstName: "John", LastName: "Doe", Phone: "+41 79 123 45 67", Email: "john@example.com"}

	tests := map[string]func() (string, error){
		"text":  func() (string, error) { return qrcodeutils.GenerateTerminalTextCode(ctx, "Hello") },
		"url":   func() (string, error) { return qrcodeutils.GenerateTerminalURLCode(ctx, "example.com") },
		"email": func() (string, error) { return qrcodeutils.GenerateTerminalEmailCode(ctx, "john@example.com", "Hi", "Body") },
		"phone": func() (string, error) { return qrcodeutils.GenerateTerminalPhoneCode(ctx, "+41 79 123 45 67") },
		"sms":   func() (string, error) { return qrcodeutils.GenerateTerminalSMSCode(ctx, "+41791234567", "Hello") },
		"wifi":  func() (string, error) { return qrcodeutils.GenerateTerminalWiFiCode(ctx, "MyWifi", "secret", "WPA", false) },
		"vcard": func() (string, error) { return qrcodeutils.GenerateTerminalVCardCode(ctx, contact) },
		"mecard": func() (string, error) {
			return qrcodeutils.GenerateTerminalMeCardCode(ctx, contact)
		},
		"geo": func() (string, error) { return qrcodeutils.GenerateTerminalGeoCode(ctx, 47.3769, 8.5417) },
		"event": func() (string, error) {
			return qrcodeutils.GenerateTerminalEventCode(ctx, &qrcodeutils.Event{
				Summary: "Meeting",
				Start:   time.Date(2027, 1, 2, 14, 0, 0, 0, time.UTC),
			})
		},
		"swiss-qr-bill": func() (string, error) { return qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, validSwissQRBill()) },
	}

	for name, generate := range tests {
		t.Run(name+" returns a multi line code", func(t *testing.T) {
			code, err := generate()
			require.NoError(t, err)
			require.NotEmpty(t, code)
			require.Contains(t, code, "\n")
		})
	}
}

func Test_GenerateTerminalCode_InvalidInput(t *testing.T) {
	ctx := context.Background()

	t.Run("empty text", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalTextCode(ctx, "")
		require.Error(t, err)
	})

	t.Run("empty url", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalURLCode(ctx, "")
		require.Error(t, err)
	})

	t.Run("invalid email", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalEmailCode(ctx, "not-an-email", "", "")
		require.Error(t, err)
	})

	t.Run("invalid phone", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalPhoneCode(ctx, "abc")
		require.Error(t, err)
	})

	t.Run("wifi without password", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalWiFiCode(ctx, "MyWifi", "", "WPA", false)
		require.Error(t, err)
	})

	t.Run("vcard without contact", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalVCardCode(ctx, nil)
		require.Error(t, err)
	})

	t.Run("mecard without name", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalMeCardCode(ctx, &qrcodeutils.Contact{Phone: "+41791234567"})
		require.Error(t, err)
	})

	t.Run("geo with invalid latitude", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalGeoCode(ctx, 91, 0)
		require.Error(t, err)
	})

	t.Run("event without start", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalEventCode(ctx, &qrcodeutils.Event{Summary: "Meeting"})
		require.Error(t, err)
	})
}

func Test_GenerateTerminalSwissQRBillCode_Validation(t *testing.T) {
	ctx := context.Background()

	t.Run("nil bill", func(t *testing.T) {
		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, nil)
		require.Error(t, err)
	})

	t.Run("invalid IBAN checksum", func(t *testing.T) {
		bill := validSwissQRBill()
		bill.IBAN = "CH0000000000000000000"

		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill)
		require.Error(t, err)
	})

	t.Run("QRR with a regular IBAN", func(t *testing.T) {
		bill := validSwissQRBill()
		bill.IBAN = "CH9300762011623852957"

		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill)
		require.Error(t, err)
	})

	t.Run("invalid QR reference checksum", func(t *testing.T) {
		bill := validSwissQRBill()
		bill.Reference = "210000000003139471430009018"

		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill)
		require.Error(t, err)
	})

	t.Run("SCOR with a regular IBAN", func(t *testing.T) {
		bill := validSwissQRBill()
		bill.IBAN = "CH9300762011623852957"
		bill.ReferenceType = qrcodeutils.SwissQRBillReferenceTypeSCOR
		bill.Reference = "RF18539007547034"

		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill)
		require.NoError(t, err)
	})

	t.Run("NON with a reference", func(t *testing.T) {
		bill := validSwissQRBill()
		bill.IBAN = "CH9300762011623852957"
		bill.ReferenceType = qrcodeutils.SwissQRBillReferenceTypeNON

		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill)
		require.Error(t, err)
	})

	t.Run("unsupported currency", func(t *testing.T) {
		bill := validSwissQRBill()
		bill.Currency = "USD"

		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill)
		require.Error(t, err)
	})

	t.Run("invalid creditor country", func(t *testing.T) {
		bill := validSwissQRBill()
		bill.Creditor.Country = "Switzerland"

		_, err := qrcodeutils.GenerateTerminalSwissQRBillCode(ctx, bill)
		require.Error(t, err)
	})
}
