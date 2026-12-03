package pdfutils_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Read a PDF file and get its content as plain text.
func ExamplePdf2Text() {
	ctx := context.Background()

	// Create a small PDF to read. In real usage this is your own PDF file.
	tempDir := mustutils.Must(os.MkdirTemp("", "pdfutils-example"))
	defer os.RemoveAll(tempDir)

	pdfPath := filepath.Join(tempDir, "example.pdf")
	mustutils.Must0(os.WriteFile(pdfPath, buildMinimalPdf("Hello PDF"), 0o600))

	// Read the PDF as plain text.
	text := mustutils.Must(pdfutils.Pdf2Text(ctx, pdfPath))

	fmt.Println(strings.Contains(text, "Hello PDF"))

	// Output: true
}
