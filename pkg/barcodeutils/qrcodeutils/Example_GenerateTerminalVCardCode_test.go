package qrcodeutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code containing a vCard contact.
func ExampleGenerateTerminalVCardCode() {
	ctx := context.Background()

	code := mustutils.Must(qrcodeutils.GenerateTerminalVCardCode(ctx, &qrcodeutils.Contact{
		FirstName:    "John",
		LastName:     "Doe",
		Organization: "Example AG",
		Phone:        "+41 79 123 45 67",
		Email:        "john@example.com",
	}))

	fmt.Println(code)
}
