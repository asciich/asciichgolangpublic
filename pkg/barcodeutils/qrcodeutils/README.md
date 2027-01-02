# qrcodeutils

Handle QRCodes. The package is part of [barcodeutils](../README.md).

It generates QR codes which can be printed in a terminal for the following types: text, URL, email, phone, SMS, Wi-Fi, vCard, MeCard, geo location, calendar event and Swiss QR-bill.

URLs are parsed using the [urlsutils](../../urlsutils/README.md) package.

## Usage

```golang
package main

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
)

func main() {
	code, err := qrcodeutils.GenerateTerminalWiFiCode(context.Background(), "MyWifi", "secret", qrcodeutils.WiFiEncryptionWPA, false)
	if err != nil {
		panic(err)
	}

	fmt.Println(code)
}
```

The same functionality is available on the command line:

```bash
asciichgolangpublic barcode qrcode generate wifi --ssid MyWifi --password secret
```

## Examples

- [Example_GenerateTerminalTextCode_test.go](Example_GenerateTerminalTextCode_test.go)
- [Example_GenerateTerminalURLCode_test.go](Example_GenerateTerminalURLCode_test.go)
- [Example_GenerateTerminalEmailCode_test.go](Example_GenerateTerminalEmailCode_test.go)
- [Example_GenerateTerminalPhoneCode_test.go](Example_GenerateTerminalPhoneCode_test.go)
- [Example_GenerateTerminalSMSCode_test.go](Example_GenerateTerminalSMSCode_test.go)
- [Example_GenerateTerminalWiFiCode_test.go](Example_GenerateTerminalWiFiCode_test.go)
- [Example_GenerateTerminalVCardCode_test.go](Example_GenerateTerminalVCardCode_test.go)
- [Example_GenerateTerminalMeCardCode_test.go](Example_GenerateTerminalMeCardCode_test.go)
- [Example_GenerateTerminalGeoCode_test.go](Example_GenerateTerminalGeoCode_test.go)
- [Example_GenerateTerminalEventCode_test.go](Example_GenerateTerminalEventCode_test.go)
- [Example_GenerateTerminalSwissQRBillCode_test.go](Example_GenerateTerminalSwissQRBillCode_test.go)

## Specifications

For specifications see [qrcodeutils.spec.md](qrcodeutils.spec.md)
