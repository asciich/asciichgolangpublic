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
```

`ContainsPhoneNumber` uses the phone number detection of the [textutils](../../textutils/README.md) package.

## Examples

- [Example_pdf2text_test.go](Example_pdf2text_test.go)
- [Example_containsphonenumber_test.go](Example_containsphonenumber_test.go)

## Specifications

For specifications see [pdfutils.spec.md](pdfutils.spec.md)
