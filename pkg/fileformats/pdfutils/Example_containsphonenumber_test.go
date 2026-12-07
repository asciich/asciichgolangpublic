package pdfutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func ExampleContainsPhoneNumber() {
	ctx := context.Background()

	// Check if a PDF contains a phone number.
	// Swiss numbers (e.g. '079 111 22 33' or '+41 79 111 22 33') and international
	// numbers of other European countries (e.g. '+49 170 1234567') are detected.
	containsPhoneNumber := mustutils.Must(pdfutils.ContainsPhoneNumber(ctx, "/path/to/file.pdf"))

	fmt.Println(containsPhoneNumber)

	// No '// Output:' comment since the result depends on the PDF.
	// The example is compiled but not executed.
}
