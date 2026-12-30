# pdfutils specifications

These are the specifications for the [`pdfutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The `Pdf2Text(ctx context.Context, pdfPath string) (string, error)` reads the PDF and returns its content as text.
    - Text inside form XObjects is included. PDFs merged by `gopdf` draw the original pages as form XObjects, so this is required to read back the result of `Concat`.
- The `ContainsPhoneNumber(ctx context.Context, pdfPath string) (bool, error)` reads the PDF and returns `true` if it contains a phone number, `false` otherwise.
    - The text of the PDF is extracted using `Pdf2Text`.
    - The phone number detection is done by `ContainsPhoneNumber` of the [textutils](../../textutils/README.md) package. The supported notations are defined in the [textutils specifications](../../textutils/textutils.spec.md). The detection is not reimplemented in `pdfutils`.
    - An empty `pdfPath` returns an error.
    - A file which does not exist or which is not a valid PDF returns `false` and an error.
    - A PDF without a text layer (e.g. a scan) returns `false` and no error.
    - Phone numbers are searched in the text of all pages. A number which is split across two pages is not detected.
    - No root privileges are required.
- The `Concat(ctx context.Context, inputPaths []string, outputPath string) error` merges the PDFs `inputPaths` into the PDF `outputPath`.
    - The pages are written in the order of `inputPaths`. The pages inside every input PDF keep their order.
    - An already existing `outputPath` is overwritten.
    - An empty `inputPaths`, an empty entry in `inputPaths` or an empty `outputPath` returns an error.
    - The `outputPath` must end with `.pdf`. Otherwise an error is returned.
    - The `outputPath` must not be one of the `inputPaths`. Otherwise an error is returned.
    - An input file which does not exist returns an error.
    - The parameter validation is shared by all implementations (`genericpdfutils.CheckConcatParameters`).
    - The `nativepdfutils` implementation uses `gopdf` and needs no external tools.
        - PDFs which can not be imported by `gopdf` return an error. The native implementation never falls back to another implementation.
    - The `commandexecutorpdfutils` implementation uses Ghostscript (`gs`) which must be installed on the target machine.
    - No root privileges are required.

### Native import limit and Ghostscript fallback

- Native import limit: the native import may fail on newer PDFs (PDF 1.5+ with compressed object streams). In that case `commandexecutorpdfutils.Concat` (Ghostscript) is able to merge the PDFs.
- The convenience function `pdfutils.Concat` therefore has an automatic fallback to Ghostscript:
    - The parameters are validated first (`genericpdfutils.CheckConcatParameters`). Invalid parameters return an error and never trigger the fallback.
    - Then the native implementation `nativepdfutils.Concat` is used.
    - If the native implementation fails, `commandexecutorpdfutils.Concat` is executed on localhost (using the `commandexecutorexecoo` executor) as fallback. The reason for the fallback is logged.
    - The fallback is not used if the context is done. The error of the native implementation is returned in this case.
    - If the fallback fails as well, the returned error contains the error of the native implementation and the error of Ghostscript. This includes the case that Ghostscript (`gs`) is not installed.
    - Ghostscript is only required if the native implementation fails.
- This is a deliberate exception to the rule in the [AGENTS.md](/AGENTS.md) that the convenience functions of the parent package only delegate to the `native...` implementation. The exception applies to `pdfutils.Concat` only.
- Callers who do not want the fallback use `nativepdfutils.Concat` directly. Callers who want to use Ghostscript only (or on a remote host) use `commandexecutorpdfutils.Concat`.
