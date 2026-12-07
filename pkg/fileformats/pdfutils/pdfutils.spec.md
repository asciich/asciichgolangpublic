# pdfutils specifications

These are the specifications for the [`pdfutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The `Pdf2Text(ctx context.Context, pdfPath string) (string, error)` reads the PDF and returns its content as text.
- The `ContainsPhoneNumber(ctx context.Context, pdfPath string) (bool, error)` reads the PDF and returns `true` if it contains a phone number, `false` otherwise.
    - The text of the PDF is extracted using `Pdf2Text`.
    - The phone number detection is done by `ContainsPhoneNumber` of the [textutils](../../textutils/README.md) package. The supported notations are defined in the [textutils specifications](../../textutils/textutils.spec.md). The detection is not reimplemented in `pdfutils`.
    - An empty `pdfPath` returns an error.
    - A file which does not exist or which is not a valid PDF returns `false` and an error.
    - A PDF without a text layer (e.g. a scan) returns `false` and no error.
    - Phone numbers are searched in the text of all pages. A number which is split across two pages is not detected.
    - No root privileges are required.
