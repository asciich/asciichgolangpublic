# qrcodeutils specifications

## Implementation

- In `types.go` all common QRcode types are defined as string constant.
    - Known types are:
        - `TypeText` (`"text"`): plain text
        - `TypeURL` (`"url"`): web link, e.g. `https://example.com`
        - `TypeEmail` (`"email"`): email address, with optional subject and body (`mailto:`)
        - `TypePhone` (`"phone"`): phone number (`tel:`)
        - `TypeSMS` (`"sms"`): SMS with recipient and message (`SMSTO:` / `sms:`)
        - `TypeWiFi` (`"wifi"`): Wi-Fi credentials (`WIFI:T:WPA;S:<ssid>;P:<password>;;`)
        - `TypeVCard` (`"vcard"`): contact card (`BEGIN:VCARD ... END:VCARD`)
        - `TypeMeCard` (`"mecard"`): compact contact format (`MECARD:N:...;;`)
        - `TypeGeo` (`"geo"`): geographic location (`geo:<lat>,<lon>`)
        - `TypeEvent` (`"event"`): calendar event (`BEGIN:VEVENT ... END:VEVENT`)
        - `TypeSwissQRBill` (`"swiss-qr-bill"`): Swiss QR-bill payment slip (`SPC` payload)
- The `GenerateTerminal<type>Code(ctx context.Context, data...) (code string, err error)` can be used to generate a QRCode which can be printed using a terminal.
    - Examples: `GenerateTerminalURLCode`, `GenerateTerminalWiFiCode`, `GenerateTerminalVCardCode`
