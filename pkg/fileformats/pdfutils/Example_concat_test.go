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

// Merge multiple PDF files into one PDF file.
func ExampleConcat() {
	ctx := context.Background()

	// Create two small PDFs to merge. In real usage these are your own PDF files.
	tempDir := mustutils.Must(os.MkdirTemp("", "pdfutils-example"))
	defer os.RemoveAll(tempDir)

	firstPath := filepath.Join(tempDir, "first.pdf")
	secondPath := filepath.Join(tempDir, "second.pdf")
	mergedPath := filepath.Join(tempDir, "merged.pdf")

	mustutils.Must0(os.WriteFile(firstPath, buildMinimalPdf("First document"), 0o600))
	mustutils.Must0(os.WriteFile(secondPath, buildMinimalPdf("Second document"), 0o600))

	// Merge the PDFs in the given order.
	mustutils.Must0(pdfutils.Concat(ctx, []string{firstPath, secondPath}, mergedPath))

	// Read the merged PDF back to show it contains both documents.
	text := mustutils.Must(pdfutils.Pdf2Text(ctx, mergedPath))

	fmt.Println(strings.Contains(text, "First document") && strings.Contains(text, "Second document"))

	// Output: true
}
