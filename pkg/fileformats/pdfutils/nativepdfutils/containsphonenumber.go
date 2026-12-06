package nativepdfutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/textutils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// ContainsPhoneNumber reads the PDF file at pdfPath on localhost and returns true if its text contains a phone number.
//
// The text is extracted using [Pdf2Text] and checked using [textutils.ContainsPhoneNumber].
// For the supported phone number notations see the textutils specification.
//
// PDFs without a text layer (e.g. scans) contain no text and therefore return false.
// No root privileges are required.
func ContainsPhoneNumber(ctx context.Context, pdfPath string) (bool, error) {
	if pdfPath == "" {
		return false, tracederrors.TracedErrorEmptyString("pdfPath")
	}

	logging.LogInfoByCtxf(ctx, "Check PDF '%s' for phone numbers started.", pdfPath)

	text, err := Pdf2Text(ctx, pdfPath)
	if err != nil {
		return false, err
	}

	ret, err := textutils.ContainsPhoneNumber(text)
	if err != nil {
		return false, tracederrors.TracedErrorf("Unable to check the text of PDF '%s' for phone numbers: %w", pdfPath, err)
	}

	if ret {
		logging.LogInfoByCtxf(ctx, "Check PDF '%s' for phone numbers finished. The PDF contains a phone number.", pdfPath)
	} else {
		logging.LogInfoByCtxf(ctx, "Check PDF '%s' for phone numbers finished. The PDF contains no phone number.", pdfPath)
	}

	return ret, nil
}
