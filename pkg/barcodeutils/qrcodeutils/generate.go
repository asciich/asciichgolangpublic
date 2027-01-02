package qrcodeutils

import (
	"context"

	"github.com/skip2/go-qrcode"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

// GetUrlParseOptions returns the options used to parse all URLs handled by this package.
//
// A missing scheme defaults to 'https'.
func GetUrlParseOptions() *urlsoptions.ParseOptions {
	return &urlsoptions.ParseOptions{
		DefaultScheme: "https",
	}
}

// Renders the payload as QR code which can be printed in a terminal.
//
// The payload itself is never logged since it may contain secrets like Wi-Fi passwords.
func generateTerminalCode(ctx context.Context, codeType Type, payload string) (string, error) {
	logging.LogInfoByCtxf(ctx, "Generate terminal QR code of type '%s' started.", codeType)

	qr, err := qrcode.New(payload, qrcode.Medium)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to generate QR code of type '%s': %w", codeType, err)
	}

	// Rendering is optimized for terminals with a dark background.
	ret := qr.ToSmallString(false)

	logging.LogInfoByCtxf(ctx, "Generate terminal QR code of type '%s' finished. The payload has '%d' bytes.", codeType, len(payload))

	return ret, nil
}

// GenerateTerminalTextCode generates a QR code containing plain text.
func GenerateTerminalTextCode(ctx context.Context, text string) (code string, err error) {
	payload, err := textPayload(text)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeText, payload)
}

// GenerateTerminalURLCode generates a QR code containing a URL.
//
// The URL is parsed using urlsutils. A missing scheme defaults to 'https'.
func GenerateTerminalURLCode(ctx context.Context, rawUrl string) (code string, err error) {
	payload, err := urlPayload(ctx, rawUrl)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeURL, payload)
}

// GenerateTerminalEmailCode generates a QR code containing a 'mailto:' link.
//
// The subject and body are optional.
func GenerateTerminalEmailCode(ctx context.Context, address string, subject string, body string) (code string, err error) {
	payload, err := emailPayload(address, subject, body)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeEmail, payload)
}

// GenerateTerminalPhoneCode generates a QR code containing a 'tel:' link.
func GenerateTerminalPhoneCode(ctx context.Context, number string) (code string, err error) {
	payload, err := phonePayload(number)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypePhone, payload)
}

// GenerateTerminalSMSCode generates a QR code containing an SMS with a recipient and an optional message.
func GenerateTerminalSMSCode(ctx context.Context, number string, message string) (code string, err error) {
	payload, err := smsPayload(number, message)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeSMS, payload)
}

// GenerateTerminalWiFiCode generates a QR code containing Wi-Fi credentials.
//
// The encryption is 'WPA' (default if empty), 'WEP' or 'nopass'.
// A password is required for 'WPA' and 'WEP' and not allowed for 'nopass'.
func GenerateTerminalWiFiCode(ctx context.Context, ssid string, password string, encryption string, hidden bool) (code string, err error) {
	payload, err := wifiPayload(ssid, password, encryption, hidden)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeWiFi, payload)
}

// GenerateTerminalVCardCode generates a QR code containing a vCard 3.0 contact.
func GenerateTerminalVCardCode(ctx context.Context, contact *Contact) (code string, err error) {
	payload, err := vcardPayload(ctx, contact)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeVCard, payload)
}

// GenerateTerminalMeCardCode generates a QR code containing a MeCard contact.
//
// MeCard has no title field. The title of the contact is ignored.
func GenerateTerminalMeCardCode(ctx context.Context, contact *Contact) (code string, err error) {
	payload, err := mecardPayload(ctx, contact)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeMeCard, payload)
}

// GenerateTerminalGeoCode generates a QR code containing a geographic location.
func GenerateTerminalGeoCode(ctx context.Context, latitude float64, longitude float64) (code string, err error) {
	payload, err := geoPayload(latitude, longitude)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeGeo, payload)
}

// GenerateTerminalEventCode generates a QR code containing a calendar event.
func GenerateTerminalEventCode(ctx context.Context, event *Event) (code string, err error) {
	payload, err := eventPayload(event)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeEvent, payload)
}

// GenerateTerminalSwissQRBillCode generates a QR code containing the payload of a Swiss QR-bill.
//
// Only the QR code itself is generated. It is not the complete payment part (no Swiss cross, no layout).
func GenerateTerminalSwissQRBillCode(ctx context.Context, bill *SwissQRBill) (code string, err error) {
	payload, err := swissQRBillPayload(bill)
	if err != nil {
		return "", err
	}

	return generateTerminalCode(ctx, TypeSwissQRBill, payload)
}
