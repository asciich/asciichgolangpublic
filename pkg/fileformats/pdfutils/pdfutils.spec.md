# pdfutils specifications

This are the specifications for the [`pdfutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The `Pdf2Text(ctx context.Context, pdfPath string) (string, error)` reads the PDF and returns its content as text.
