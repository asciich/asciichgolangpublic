package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code pointing to a geographic location (here the Bundeshaus in Bern).
func ExampleGenerateTerminalGeoCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalGeoCode(ctx, 46.9466, 7.4444))

	fmt.Println(code)
}
