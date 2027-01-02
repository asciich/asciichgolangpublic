package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code containing a URL. The missing scheme defaults to 'https'.
func ExampleGenerateTerminalURLCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalURLCode(ctx, "example.com"))

	fmt.Println(code)
}
