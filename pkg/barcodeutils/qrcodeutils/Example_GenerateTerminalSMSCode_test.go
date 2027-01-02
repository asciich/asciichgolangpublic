package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code which prepares an SMS with recipient and message.
func ExampleGenerateTerminalSMSCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalSMSCode(ctx, "+41791234567", "Hello"))

	fmt.Println(code)
}
