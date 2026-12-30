package nativepdfutils

import (
	"context"
	"strings"

	"github.com/ledongthuc/pdf"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Pdf2Text reads the PDF file at pdfPath on localhost and returns its content as plain text.
//
// Pages are separated by a newline. PDFs without a text layer (e.g. scans) return an empty string.
// Text inside form XObjects (e.g. pages merged by gopdf) is included.
// No root privileges are required.
func Pdf2Text(ctx context.Context, pdfPath string) (string, error) {
	if pdfPath == "" {
		return "", tracederrors.TracedErrorEmptyString("pdfPath")
	}

	logging.LogInfoByCtxf(ctx, "Pdf2Text of '%s' started.", pdfPath)

	file, reader, err := pdf.Open(pdfPath)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to open PDF '%s': %w", pdfPath, err)
	}
	defer file.Close()

	fonts := make(map[string]*pdf.Font) // shared between pages so fonts are parsed only once
	numPages := reader.NumPage()

	pages := make([]string, 0, numPages)
	for i := 1; i <= numPages; i++ {
		// Allow the caller to cancel long running extractions.
		if err := ctx.Err(); err != nil {
			return "", tracederrors.TracedErrorf("Pdf2Text of '%s' aborted before page '%d': %w", pdfPath, i, err)
		}

		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}

		text, err := page.GetPlainText(fonts)
		if err != nil {
			return "", tracederrors.TracedErrorf("Unable to extract text of page '%d' of PDF '%s': %w", i, pdfPath, err)
		}

		// Pages created by merging tools (e.g. gopdf) draw the original page as form XObject.
		formText := extractXObjectText(page.V.Key("Contents"), page.Resources(), false, 0)
		if formText != "" {
			if text != "" && !strings.HasSuffix(text, "\n") {
				text += "\n"
			}

			text += formText
		}

		pages = append(pages, text)
	}

	ret := strings.Join(pages, "\n")

	logging.LogInfoByCtxf(ctx, "Pdf2Text of '%s' finished. Extracted '%d' pages.", pdfPath, numPages)

	return ret, nil
}
