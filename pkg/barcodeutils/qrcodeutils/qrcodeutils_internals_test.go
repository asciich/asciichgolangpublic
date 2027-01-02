package qrcodeutils

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// The payload builders are tested directly since the exact payload format
// can not be verified through the rendered terminal output.

func Test_textPayload(t *testing.T) {
	t.Run("text is used as is", func(t *testing.T) {
		payload, err := textPayload("Hello world")
		require.NoError(t, err)
		require.Equal(t, "Hello world", payload)
	})
}

func Test_emailPayload(t *testing.T) {
	t.Run("address only", func(t *testing.T) {
		payload, err := emailPayload("john@example.com", "", "")
		require.NoError(t, err)
		require.Equal(t, "mailto:john@example.com", payload)
	})

	t.Run("subject and body are escaped", func(t *testing.T) {
		payload, err := emailPayload("john@example.com", "Hello World", "Line 1")
		require.NoError(t, err)
		require.Equal(t, "mailto:john@example.com?subject=Hello%20World&body=Line%201", payload)
	})
}

func Test_phoneAndSmsPayload(t *testing.T) {
	t.Run("phone number is normalized", func(t *testing.T) {
		payload, err := phonePayload("+41 79 123 45 67")
		require.NoError(t, err)
		require.Equal(t, "tel:+41791234567", payload)
	})

	t.Run("sms", func(t *testing.T) {
		payload, err := smsPayload("+41 79 123 45 67", "Hello")
		require.NoError(t, err)
		require.Equal(t, "SMSTO:+41791234567:Hello", payload)
	})
}

func Test_wifiPayload(t *testing.T) {
	t.Run("special characters are escaped and hidden is set", func(t *testing.T) {
		payload, err := wifiPayload("My;SSID", "pa:ss", "WPA", true)
		require.NoError(t, err)
		require.Equal(t, `WIFI:T:WPA;S:My\;SSID;P:pa\:ss;H:true;;`, payload)
	})

	t.Run("nopass has no password", func(t *testing.T) {
		payload, err := wifiPayload("Guest", "", "nopass", false)
		require.NoError(t, err)
		require.Equal(t, "WIFI:T:nopass;S:Guest;;", payload)
	})

	t.Run("empty encryption defaults to WPA", func(t *testing.T) {
		payload, err := wifiPayload("Home", "secret", "", false)
		require.NoError(t, err)
		require.Equal(t, "WIFI:T:WPA;S:Home;P:secret;;", payload)
	})

	t.Run("password with nopass is rejected", func(t *testing.T) {
		_, err := wifiPayload("Guest", "secret", "nopass", false)
		require.Error(t, err)
	})

	t.Run("unknown encryption is rejected", func(t *testing.T) {
		_, err := wifiPayload("Home", "secret", "WPA9", false)
		require.Error(t, err)
	})
}

func Test_contactPayloads(t *testing.T) {
	ctx := context.Background()
	contact := &Contact{FirstName: "John", LastName: "Doe", Phone: "+41 79 123 45 67", Email: "john@example.com"}

	t.Run("vcard", func(t *testing.T) {
		payload, err := vcardPayload(ctx, contact)
		require.NoError(t, err)
		require.Equal(t, "BEGIN:VCARD\r\nVERSION:3.0\r\nN:Doe;John;;;\r\nFN:John Doe\r\nTEL:+41791234567\r\nEMAIL:john@example.com\r\nEND:VCARD", payload)
	})

	t.Run("mecard", func(t *testing.T) {
		payload, err := mecardPayload(ctx, contact)
		require.NoError(t, err)
		require.Equal(t, "MECARD:N:Doe,John;TEL:+41791234567;EMAIL:john@example.com;;", payload)
	})

	t.Run("the given contact is not modified", func(t *testing.T) {
		_, err := vcardPayload(ctx, contact)
		require.NoError(t, err)
		require.Equal(t, "+41 79 123 45 67", contact.Phone)
	})

	t.Run("vcard escapes special characters", func(t *testing.T) {
		payload, err := vcardPayload(ctx, &Contact{LastName: "Doe, Jr.", Note: "a;b\nc"})
		require.NoError(t, err)
		require.Contains(t, payload, `N:Doe\, Jr.;;;;`)
		require.Contains(t, payload, `NOTE:a\;b\nc`)
	})
}

func Test_geoPayload(t *testing.T) {
	t.Run("valid coordinates", func(t *testing.T) {
		payload, err := geoPayload(47.3769, 8.5417)
		require.NoError(t, err)
		require.Equal(t, "geo:47.3769,8.5417", payload)
	})

	t.Run("invalid longitude", func(t *testing.T) {
		_, err := geoPayload(0, 181)
		require.Error(t, err)
	})
}

func Test_eventPayload(t *testing.T) {
	start := time.Date(2027, 1, 2, 14, 0, 0, 0, time.UTC)

	t.Run("full event", func(t *testing.T) {
		payload, err := eventPayload(&Event{
			Summary:  "Meeting",
			Location: "Bern",
			Start:    start,
			End:      start.Add(time.Hour),
		})
		require.NoError(t, err)
		require.Equal(t, "BEGIN:VEVENT\r\nSUMMARY:Meeting\r\nDTSTART:20270102T140000Z\r\nDTEND:20270102T150000Z\r\nLOCATION:Bern\r\nEND:VEVENT", payload)
	})

	t.Run("end before start is rejected", func(t *testing.T) {
		_, err := eventPayload(&Event{Summary: "Meeting", Start: start, End: start.Add(-time.Hour)})
		require.Error(t, err)
	})
}

func Test_swissQRBillPayload(t *testing.T) {
	bill := &SwissQRBill{
		IBAN: "CH44 3199 9123 0008 8901 2",
		Creditor: SwissQRBillAddress{
			Name:        "Robert Schneider AG",
			Street:      "Rue du Lac",
			HouseNumber: "1268",
			PostalCode:  "2501",
			Town:        "Biel",
			Country:     "CH",
		},
		Amount:                1949.75,
		Currency:              "CHF",
		ReferenceType:         SwissQRBillReferenceTypeQRR,
		Reference:             "21 00000 00003 13947 14300 09017",
		AdditionalInformation: "Order of 15 June 2020",
	}

	t.Run("payload without debtor", func(t *testing.T) {
		payload, err := swissQRBillPayload(bill)
		require.NoError(t, err)

		expected := []string{
			"SPC", "0200", "1", "CH4431999123000889012",
			"S", "Robert Schneider AG", "Rue du Lac", "1268", "2501", "Biel", "CH",
			"", "", "", "", "", "", "",
			"1949.75", "CHF",
			"", "", "", "", "", "", "",
			"QRR", "210000000003139471430009017", "Order of 15 June 2020", "EPD",
		}
		require.Equal(t, strings.Join(expected, "\n"), payload)
		require.Len(t, strings.Split(payload, "\n"), 31)
	})

	t.Run("open amount is empty", func(t *testing.T) {
		open := *bill
		open.Amount = 0

		payload, err := swissQRBillPayload(&open)
		require.NoError(t, err)
		require.Equal(t, "", strings.Split(payload, "\n")[18])
	})

	t.Run("debtor is added", func(t *testing.T) {
		withDebtor := *bill
		withDebtor.Debtor = &SwissQRBillAddress{Name: "Pia Rutschmann", PostalCode: "9000", Town: "St. Gallen", Country: "CH"}

		payload, err := swissQRBillPayload(&withDebtor)
		require.NoError(t, err)

		lines := strings.Split(payload, "\n")
		require.Len(t, lines, 31)
		require.Equal(t, "S", lines[20])
		require.Equal(t, "Pia Rutschmann", lines[21])
	})
}
