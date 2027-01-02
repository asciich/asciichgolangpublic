package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code which starts a phone call.
func ExampleGenerateTerminalPhoneCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalPhoneCode(ctx, "+41 79 123 45 67"))

	fmt.Println(code)
}
