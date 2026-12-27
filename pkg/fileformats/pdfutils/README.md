# pdfutils

Utilities to work with PDF files.

## Usage

```golang
import (
    "github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
)

// Extract the text of a PDF:
text, err := pdfutils.Pdf2Text(ctx, "/path/to/file.pdf")

// Check if a PDF contains a phone number:
containsPhoneNumber, err := pdfutils.ContainsPhoneNumber(ctx, "/path/to/file.pdf")

// Merge multiple PDFs into one PDF (in the given order):
err = pdfutils.Concat(ctx, []string{"/path/to/first.pdf", "/path/to/second.pdf"}, "/path/to/merged.pdf")
```

`ContainsPhoneNumber` uses the phone number detection of the [textutils](../../textutils/README.md) package.

## Concat: native implementation with Ghostscript fallback

`Concat` is implemented natively in golang using `gopdf`.

The native import may fail on newer PDFs (PDF 1.5+ with compressed object streams). Therefore the convenience function `pdfutils.Concat` automatically falls back to Ghostscript (`gs`) if the native implementation fails. Ghostscript must be installed on the machine for the fallback to work.

- Use `nativepdfutils.Concat` directly to use the native implementation only (no fallback).
- Use `commandexecutorpdfutils.Concat` to use Ghostscript only. It works with every command executor, including remote hosts.

## Tests

The tests which use Ghostscript (`gs`) are skipped in the Github CI. This applies to the `commandexecutorpdfutils` implementations and to the test creating a PDF 1.5 file using `gs`. All other tests, including the native implementation, run in every CI.

## Examples

- [Example_pdf2text_test.go](Example_pdf2text_test.go)
- [Example_containsphonenumber_test.go](Example_containsphonenumber_test.go)
- [Example_concat_test.go](Example_concat_test.go)

## Specifications

For specifications see [pdfutils.spec.md](pdfutils.spec.md)
