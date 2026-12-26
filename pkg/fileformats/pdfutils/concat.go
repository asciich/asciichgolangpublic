package pdfutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/commandexecutorpdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/genericpdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/nativepdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Concat merges the PDF files inputPaths in the given order into the PDF file outputPath on localhost.
//
// This convenience function first uses the native implementation [nativepdfutils.Concat].
// If the native implementation fails (e.g. for PDF 1.5+ files with compressed object streams
// which can not be imported natively) it falls back to Ghostscript using [commandexecutorpdfutils.Concat]
// on localhost. Ghostscript ('gs') must be installed for the fallback to work.
//
// This is a deliberate exception to the rule that convenience functions only delegate to the native implementation.
// See the pdfutils specification. Use [nativepdfutils.Concat] directly to avoid the fallback.
//
// Invalid parameters are rejected before any implementation is called and never trigger the fallback.
// The fallback is also not used if the context is done.
//
// No root privileges are required.
func Concat(ctx context.Context, inputPaths []string, outputPath string) error {
	err := genericpdfutils.CheckConcatParameters(inputPaths, outputPath)
	if err != nil {
		return err
	}

	nativeErr := nativepdfutils.Concat(ctx, inputPaths, outputPath)
	if nativeErr == nil {
		return nil
	}

	ctxErr := ctx.Err()
	if ctxErr != nil {
		logging.LogInfoByCtxf(ctx, "No Ghostscript fallback for concat of PDFs as '%s' since the context is done: %s", outputPath, ctxErr)
		return nativeErr
	}

	logging.LogInfoByCtxf(ctx, "Native concat of PDFs as '%s' failed: %s. Falling back to Ghostscript.", outputPath, nativeErr)

	err = commandexecutorpdfutils.Concat(ctx, commandexecutorexecoo.Exec(), inputPaths, outputPath)
	if err != nil {
		return tracederrors.TracedErrorf(
			"Concat of PDFs as '%s' failed. Native implementation: %v. Ghostscript fallback: %w",
			outputPath,
			nativeErr,
			err,
		)
	}

	return nil
}
