# pdfutils

Utilities to work with PDF files.

## Usage

```golang
import (
    "github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
)

text, err := pdfutils.Pdf2Text(ctx, "/path/to/file.pdf")
```