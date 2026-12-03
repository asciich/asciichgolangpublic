package pdfutils_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/nativepdfutils"
)

type pdfImplementation struct {
	Name    string
	Pdf2Text func(ctx context.Context, pdfPath string) (string, error)
}

func getPdfImplementations() []pdfImplementation {
	return []pdfImplementation{
		{Name: "convenience", Pdf2Text: pdfutils.Pdf2Text},
		{Name: "native", Pdf2Text: nativepdfutils.Pdf2Text},
	}
}

// buildMinimalPdf creates a valid single page PDF containing the given text.
func buildMinimalPdf(text string) []byte {
	content := fmt.Sprintf("BT /F1 24 Tf 72 700 Td (%s) Tj ET", text)
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content),
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
	}

	var buf bytes.Buffer
	buf.WriteString("%PDF-1.4\n")

	offsets := []int{}
	for i, obj := range objects {
		offsets = append(offsets, buf.Len())
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}

	xrefOffset := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", len(objects)+1)
	buf.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xrefOffset)

	return buf.Bytes()
}

func Test_Pdf2Text(t *testing.T) {
	for _, impl := range getPdfImplementations() {
		impl := impl

		t.Run(impl.Name+"_returns text of PDF", func(t *testing.T) {
			ctx := context.Background()
			pdfPath := filepath.Join(t.TempDir(), "hello.pdf")
			require.NoError(t, os.WriteFile(pdfPath, buildMinimalPdf("Hello PDF"), 0o600))

			text, err := impl.Pdf2Text(ctx, pdfPath)
			require.NoError(t, err)
			require.Contains(t, text, "Hello PDF")
		})

		t.Run(impl.Name+"_empty path returns error", func(t *testing.T) {
			_, err := impl.Pdf2Text(context.Background(), "")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_non existing file returns error", func(t *testing.T) {
			_, err := impl.Pdf2Text(context.Background(), filepath.Join(t.TempDir(), "missing.pdf"))
			require.Error(t, err)
		})

		t.Run(impl.Name+"_file which is not a PDF returns error", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "not-a-pdf.pdf")
			require.NoError(t, os.WriteFile(path, []byte("plain text"), 0o600))

			_, err := impl.Pdf2Text(context.Background(), path)
			require.Error(t, err)
		})

		t.Run(impl.Name+"_canceled context returns error", func(t *testing.T) {
			pdfPath := filepath.Join(t.TempDir(), "hello.pdf")
			require.NoError(t, os.WriteFile(pdfPath, buildMinimalPdf("Hello PDF"), 0o600))

			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := impl.Pdf2Text(ctx, pdfPath)
			require.Error(t, err)
		})
	}
}
