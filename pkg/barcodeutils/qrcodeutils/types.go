package qrcodeutils

// Type identifies the kind of content encoded in a QR code.
type Type = string

const (
	TypeText        Type = "text"
	TypeURL         Type = "url"
	TypeEmail       Type = "email"
	TypePhone       Type = "phone"
	TypeSMS         Type = "sms"
	TypeWiFi        Type = "wifi"
	TypeVCard       Type = "vcard"
	TypeMeCard      Type = "mecard"
	TypeGeo         Type = "geo"
	TypeEvent       Type = "event"
	TypeSwissQRBill Type = "swiss-qr-bill"
)

// Supported Wi-Fi encryption values for GenerateTerminalWiFiCode.
const (
	WiFiEncryptionWPA  = "WPA"
	WiFiEncryptionWEP  = "WEP"
	WiFiEncryptionNone = "nopass"
)
