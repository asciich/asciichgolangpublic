package pdfutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/nativepdfutils"
)

// Pdf2Text reads the PDF at pdfPath and returns its content as plain text.
//
// This is a convenience function delegating to [nativepdfutils.Pdf2Text].
func Pdf2Text(ctx context.Context, pdfPath string) (string, error) {
	return nativepdfutils.Pdf2Text(ctx, pdfPath)
}
