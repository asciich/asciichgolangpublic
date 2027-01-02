package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code with Wi-Fi credentials. Phones can join the network by scanning it.
func ExampleGenerateTerminalWiFiCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalWiFiCode(ctx, "MyWifi", "secret", qrcodeutils.WiFiEncryptionWPA, false))

	fmt.Println(code)
}
