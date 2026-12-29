package pdfutils_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

// Test_Concat_FallbackToGhostscript validates that PDFs with compressed object streams (PDF 1.5+) can be merged by the
// convenience function. Depending on the gopdf version the native implementation handles them or the Ghostscript
// fallback is used. In both cases the merged PDF must contain all documents.
//
// Ghostscript ('gs') must be installed to create the PDF 1.5 test file. This subtest is skipped in the Github CI.
func Test_Concat_FallbackToGhostscript(t *testing.T) {
	t.Run("PDF 1.5 with object streams is merged", func(t *testing.T) {
		skipInGithubCiIfGhostscriptRequired(t, true)

		ctx := context.Background()
		tempDir := t.TempDir()

		plain := writeConcatTestPdf(t, tempDir, "plain.pdf", "PlainDocument")
		source := writeConcatTestPdf(t, tempDir, "source.pdf", "CompressedDocument")
		compressed := filepath.Join(tempDir, "compressed.pdf")
		output := filepath.Join(tempDir, "output.pdf")

		_, err := commandexecutorexecoo.Exec().RunCommand(
			ctx,
			&parameteroptions.RunCommandOptions{
				Command: []string{
					"gs",
					"-dBATCH",
					"-dNOPAUSE",
					"-q",
					"-sDEVICE=pdfwrite",
					"-dCompatibilityLevel=1.5",
					"-sOutputFile=" + compressed,
					source,
				},
			},
		)
		require.NoError(t, err)

		require.NoError(t, pdfutils.Concat(ctx, []string{plain, compressed}, output))

		text, err := pdfutils.Pdf2Text(ctx, output)
		require.NoError(t, err)
		require.Contains(t, text, "PlainDocument")
		require.Contains(t, text, "CompressedDocument")
	})

	t.Run("invalid parameters do not trigger the fallback", func(t *testing.T) {
		require.Error(t, pdfutils.Concat(context.Background(), nil, filepath.Join(t.TempDir(), "output.pdf")))
	})

	t.Run("canceled context returns error", func(t *testing.T) {
		tempDir := t.TempDir()
		first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")

		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		require.Error(t, pdfutils.Concat(ctx, []string{first}, filepath.Join(tempDir, "output.pdf")))
	})
}
