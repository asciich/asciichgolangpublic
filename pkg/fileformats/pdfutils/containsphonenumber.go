package pdfutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/nativepdfutils"
)

// ContainsPhoneNumber reads the PDF at pdfPath and returns true if it contains a phone number, false otherwise.
//
// This is a convenience function delegating to [nativepdfutils.ContainsPhoneNumber].
func ContainsPhoneNumber(ctx context.Context, pdfPath string) (bool, error) {
	return nativepdfutils.ContainsPhoneNumber(ctx, pdfPath)
}
