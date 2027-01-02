package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code containing a compact MeCard contact.
func ExampleGenerateTerminalMeCardCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalMeCardCode(ctx, &qrcodeutils.Contact{
		FirstName: "John",
		LastName:  "Doe",
		Phone:     "+41 79 123 45 67",
	}))

	fmt.Println(code)
}
