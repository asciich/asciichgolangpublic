package nativepdfutils

import (
	"context"
	"os"

	"github.com/signintech/gopdf"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/genericpdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Concat merges the PDF files inputPaths in the given order into the PDF file outputPath on localhost.
//
// The implementation is native golang using gopdf. No external tools are required.
// An already existing outputPath is overwritten.
// The outputPath must end with '.pdf' and must not be one of the input files.
//
// Known limitation: PDFs which can not be imported by gopdf (e.g. PDF 1.5+ with compressed object streams) return an error.
// This function never falls back to another implementation.
// The convenience function pdfutils.Concat falls back to Ghostscript (commandexecutorpdfutils.Concat) in this case.
//
// No root privileges are required.
func Concat(ctx context.Context, inputPaths []string, outputPath string) (err error) {
	err = genericpdfutils.CheckConcatParameters(inputPaths, outputPath)
	if err != nil {
		return err
	}

	// The underlying PDF import library may panic on broken input. Convert this into a regular error.
	defer func() {
		r := recover()
		if r != nil {
			err = tracederrors.TracedErrorf("Concat of PDFs as '%s' failed unexpectedly: %v", outputPath, r)
		}
	}()

	for _, inputPath := range inputPaths {
		info, statErr := os.Stat(inputPath)
		if statErr != nil {
			return tracederrors.TracedErrorf("Unable to access input PDF '%s': %w", inputPath, statErr)
		}

		if info.IsDir() {
			return tracederrors.TracedErrorf("Input PDF '%s' is a directory.", inputPath)
		}
	}

	logging.LogInfoByCtxf(ctx, "Concat of '%d' PDF files as '%s' started.", len(inputPaths), outputPath)

	pdf := &gopdf.GoPdf{}
	pdf.Start(gopdf.Config{PageSize: *gopdf.PageSizeA4})

	for _, inputPath := range inputPaths {
		// Allow the caller to cancel long running merges.
		ctxErr := ctx.Err()
		if ctxErr != nil {
			return tracederrors.TracedErrorf("Concat of PDFs as '%s' aborted before '%s': %w", outputPath, inputPath, ctxErr)
		}

		importErr := pdf.ImportPagesFromSource(inputPath, "/MediaBox")
		if importErr != nil {
			return tracederrors.TracedErrorf("Unable to import the pages of PDF '%s': %w", inputPath, importErr)
		}
	}

	writeErr := pdf.WritePdf(outputPath)
	if writeErr != nil {
		return tracederrors.TracedErrorf("Unable to write the concatenated PDF '%s': %w", outputPath, writeErr)
	}

	logging.LogChangedByCtxf(ctx, "Concatenated '%d' PDF files as '%s'.", len(inputPaths), outputPath)
	logging.LogInfoByCtxf(ctx, "Concat of '%d' PDF files as '%s' finished.", len(inputPaths), outputPath)

	return nil
}
