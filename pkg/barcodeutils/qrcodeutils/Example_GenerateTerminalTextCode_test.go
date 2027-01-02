package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code containing plain text and print it to the terminal.
func ExampleGenerateTerminalTextCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalTextCode(ctx, "Hello world"))

	fmt.Println(code)
}
