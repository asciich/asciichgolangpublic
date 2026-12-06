package pdfutils_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/nativepdfutils"
)

type containsPhoneNumberImplementation struct {
	Name                string
	ContainsPhoneNumber func(ctx context.Context, pdfPath string) (bool, error)
}

func getContainsPhoneNumberImplementations() []containsPhoneNumberImplementation {
	return []containsPhoneNumberImplementation{
		{
			Name:                "pdfutils",
			ContainsPhoneNumber: pdfutils.ContainsPhoneNumber,
		},
		{
			Name:                "nativepdfutils",
			ContainsPhoneNumber: nativepdfutils.ContainsPhoneNumber,
		},
	}
}

// escapePdfString escapes the characters with a special meaning inside a PDF string.
func escapePdfString(toEscape string) string {
	ret := strings.ReplaceAll(toEscape, `\`, `\\`)
	ret = strings.ReplaceAll(ret, "(", `\(`)
	ret = strings.ReplaceAll(ret, ")", `\)`)

	return ret
}

// buildPhoneNumberTestPdf returns a minimal PDF with one page per entry in pageTexts.
// Every page contains the given text in a single line using the built-in Helvetica font.
func buildPhoneNumberTestPdf(pageTexts []string) []byte {
	const firstPageObjectId = 4

	numObjects := 3 + 2*len(pageTexts)
	offsets := make([]int, numObjects+1)

	var buf bytes.Buffer

	writeObject := func(id int, body string) {
		offsets[id] = buf.Len()
		fmt.Fprintf(&buf, "%d 0 obj\n%s\nendobj\n", id, body)
	}

	kids := make([]string, 0, len(pageTexts))
	for i := range pageTexts {
		kids = append(kids, fmt.Sprintf("%d 0 R", firstPageObjectId+2*i))
	}

	buf.WriteString("%PDF-1.4\n")
	writeObject(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObject(2, fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), len(pageTexts)))
	writeObject(3, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>")

	for i, text := range pageTexts {
		pageId := firstPageObjectId + 2*i
		contentId := pageId + 1

		writeObject(pageId, fmt.Sprintf(
			"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R >> >> /Contents %d 0 R >>",
			contentId,
		))

		content := fmt.Sprintf("BT /F1 12 Tf 50 750 Td (%s) Tj ET", escapePdfString(text))
		writeObject(contentId, fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(content), content))
	}

	xrefOffset := buf.Len()
	fmt.Fprintf(&buf, "xref\n0 %d\n", numObjects+1)
	buf.WriteString("0000000000 65535 f \n")
	for id := 1; id <= numObjects; id++ {
		fmt.Fprintf(&buf, "%010d 00000 n \n", offsets[id])
	}
	fmt.Fprintf(&buf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", numObjects+1, xrefOffset)

	return buf.Bytes()
}

// writePhoneNumberTestPdf writes a test PDF to a temporary directory and returns its path.
func writePhoneNumberTestPdf(t *testing.T, pageTexts ...string) string {
	t.Helper()

	pdfPath := filepath.Join(t.TempDir(), "test.pdf")
	require.NoError(t, os.WriteFile(pdfPath, buildPhoneNumberTestPdf(pageTexts), 0o600))

	return pdfPath
}

func Test_ContainsPhoneNumber_PdfWithPhoneNumber(t *testing.T) {
	testCases := []struct {
		name      string
		pageTexts []string
	}{
		{"swiss mobile number", []string{"079 111 22 33"}},
		{"swiss mobile number international", []string{"+41 79 111 22 33"}},
		{"swiss number with bracketed area code", []string{"(044) 123 45 67"}},
		{"german number", []string{"+49 170 1234567"}},
		{"number embedded in text", []string{"Please call us on 044 123 45 67 during office hours."}},
		{"number on the second page", []string{"Page without number", "Hotline: 0800 800 800"}},
	}

	for _, impl := range getContainsPhoneNumberImplementations() {
		for _, tc := range testCases {
			t.Run(impl.Name+"_"+tc.name, func(t *testing.T) {
				ctx := context.Background()
				pdfPath := writePhoneNumberTestPdf(t, tc.pageTexts...)

				containsPhoneNumber, err := impl.ContainsPhoneNumber(ctx, pdfPath)
				require.NoError(t, err)
				require.True(t, containsPhoneNumber)
			})
		}
	}
}

func Test_ContainsPhoneNumber_PdfWithoutPhoneNumber(t *testing.T) {
	testCases := []struct {
		name      string
		pageTexts []string
	}{
		{"plain text", []string{"Hello world"}},
		{"date", []string{"Invoice date: 06.12.2026"}},
		{"iban", []string{"IBAN: CH93 0076 2011 6238 5295 7"}},
		{"too short number", []string{"079 111 22"}},
		{"too long number", []string{"079 111 22 33 44"}},
		{"multiple pages without number", []string{"First page", "Second page 2026-12-06"}},
	}

	for _, impl := range getContainsPhoneNumberImplementations() {
		for _, tc := range testCases {
			t.Run(impl.Name+"_"+tc.name, func(t *testing.T) {
				ctx := context.Background()
				pdfPath := writePhoneNumberTestPdf(t, tc.pageTexts...)

				containsPhoneNumber, err := impl.ContainsPhoneNumber(ctx, pdfPath)
				require.NoError(t, err)
				require.False(t, containsPhoneNumber)
			})
		}
	}
}

func Test_ContainsPhoneNumber_InvalidInput(t *testing.T) {
	for _, impl := range getContainsPhoneNumberImplementations() {
		t.Run(impl.Name+"_empty path", func(t *testing.T) {
			ctx := context.Background()

			containsPhoneNumber, err := impl.ContainsPhoneNumber(ctx, "")
			require.Error(t, err)
			require.False(t, containsPhoneNumber)
		})

		t.Run(impl.Name+"_not existing file", func(t *testing.T) {
			ctx := context.Background()
			pdfPath := filepath.Join(t.TempDir(), "does-not-exist.pdf")

			containsPhoneNumber, err := impl.ContainsPhoneNumber(ctx, pdfPath)
			require.Error(t, err)
			require.False(t, containsPhoneNumber)
		})

		t.Run(impl.Name+"_file is not a pdf", func(t *testing.T) {
			ctx := context.Background()
			notAPdf := filepath.Join(t.TempDir(), "not-a-pdf.pdf")
			require.NoError(t, os.WriteFile(notAPdf, []byte("Call me on 079 111 22 33"), 0o600))

			containsPhoneNumber, err := impl.ContainsPhoneNumber(ctx, notAPdf)
			require.Error(t, err)
			require.False(t, containsPhoneNumber)
		})
	}
}
