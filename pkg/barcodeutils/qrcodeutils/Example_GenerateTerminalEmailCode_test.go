package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code which opens a new email with subject and body.
func ExampleGenerateTerminalEmailCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalEmailCode(ctx, "john@example.com", "Hello", "Nice to meet you."))

	fmt.Println(code)
}
