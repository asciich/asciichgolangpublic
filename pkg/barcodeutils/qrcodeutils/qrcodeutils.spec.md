# qrcodeutils specifications

These are the specifications for the [`qrcodeutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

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
    - Available functions: `GenerateTerminalTextCode`, `GenerateTerminalURLCode`, `GenerateTerminalEmailCode`, `GenerateTerminalPhoneCode`, `GenerateTerminalSMSCode`, `GenerateTerminalWiFiCode`, `GenerateTerminalVCardCode`, `GenerateTerminalMeCardCode`, `GenerateTerminalGeoCode`, `GenerateTerminalEventCode` and `GenerateTerminalSwissQRBillCode`.
    - The `<type>` in the function name matches the constant name without the `Type` prefix.
    - The QR code is rendered using the error correction level "medium" (required by the Swiss QR-bill) and optimized for terminals with a dark background.
    - The payload is never logged since it may contain secrets like Wi-Fi passwords.

## Validation

- Every function validates its input before a QR code is generated and returns a `tracederrors` error for invalid input:
    - Empty required values are rejected.
    - Email addresses are validated.
    - Phone numbers may contain `+`, digits, spaces, `()`, `.`, `/` and `-`. They are normalized to `+` and digits.
    - Wi-Fi: The encryption is `WPA` (default), `WEP` or `nopass`. `WPA` and `WEP` require a password, `nopass` does not allow one.
    - Geo: Latitude must be between -90 and 90, longitude between -180 and 180.
    - Event: Summary and start are required. If an end is set it must not be before the start. Times are written in UTC.
    - Contacts (vCard and MeCard): At least the first name or the last name is required. MeCard has no title field.
- Special characters are escaped according to the format of the type (Wi-Fi, vCard, MeCard, iCalendar, `mailto:`).

## URL handling

- URLs are parsed using the [urlsutils](../../urlsutils/README.md) package. A missing scheme defaults to `https`. The defaults are provided by `GetUrlParseOptions`.
- URLs are logged redacted since they may contain credentials.

## Swiss QR-bill

- The payload follows the Swiss Implementation Guidelines for the QR-bill version 2.x (`SPC`, `0200`, coding type `1`).
- Only structured addresses (address type `S`) are supported.
- The following is validated:
    - IBAN: 21 characters, starts with `CH` or `LI`, valid checksum. Spaces are ignored.
    - Currency: `CHF` (default) or `EUR`.
    - Amount: between 0 and 999999999.99. An amount of `0` means the amount is open.
    - Reference type: `QRR` (requires a QR-IBAN and a valid 27 digit QR reference), `SCOR` (requires a regular IBAN and a valid ISO 11649 creditor reference) or `NON` (default, requires a regular IBAN and no reference).
    - Address field lengths and the two letter upper case country code.
    - Additional information: max. 140 characters.
- Only the QR code is generated. The complete payment part (layout, Swiss cross) is out of scope.

## Native and CommandExecutor implementations

- The package operates purely on in-memory data (no file/network I/O). Therefore no `native...` / `commandexecutor...` dual implementations are required.
