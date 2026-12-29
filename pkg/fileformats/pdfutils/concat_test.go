package pdfutils_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/continuousintegration"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/commandexecutorpdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils/nativepdfutils"
)

type concatImplementation struct {
	Name   string
	Concat func(ctx context.Context, inputPaths []string, outputPath string) error

	// RequiresGhostscript is true if the implementation always uses Ghostscript ('gs').
	// The tests of such an implementation are skipped in the Github CI.
	RequiresGhostscript bool
}

// getConcatImplementations returns all implementations of Concat.
// The commandexecutor implementations require Ghostscript ('gs') to be installed.
func getConcatImplementations() []concatImplementation {
	return []concatImplementation{
		{
			Name:   "pdfutils",
			Concat: pdfutils.Concat,
		},
		{
			Name:   "nativepdfutils",
			Concat: nativepdfutils.Concat,
		},
		{
			Name: "commandexecutorpdfutils_bash",
			Concat: func(ctx context.Context, inputPaths []string, outputPath string) error {
				return commandexecutorpdfutils.Concat(ctx, commandexecutorbashoo.Bash(), inputPaths, outputPath)
			},
			RequiresGhostscript: true,
		},
		{
			Name: "commandexecutorpdfutils_exec",
			Concat: func(ctx context.Context, inputPaths []string, outputPath string) error {
				return commandexecutorpdfutils.Concat(ctx, commandexecutorexecoo.Exec(), inputPaths, outputPath)
			},
			RequiresGhostscript: true,
		},
	}
}

// skipInGithubCiIfGhostscriptRequired skips the test in the Github CI if the test uses Ghostscript ('gs').
func skipInGithubCiIfGhostscriptRequired(t *testing.T, requiresGhostscript bool) {
	t.Helper()

	if requiresGhostscript {
		continuousintegration.SkipInGithubCi(t, "Skipped in Github CI: requires Ghostscript ('gs').")
	}
}

// writeConcatTestPdf writes a single page PDF containing text into the directory dir and returns its path.
func writeConcatTestPdf(t *testing.T, dir string, fileName string, text string) string {
	t.Helper()

	pdfPath := filepath.Join(dir, fileName)
	require.NoError(t, os.WriteFile(pdfPath, buildMinimalPdf(text), 0o600))

	return pdfPath
}

func Test_Concat(t *testing.T) {
	for _, impl := range getConcatImplementations() {
		t.Run(impl.Name+"_single file", func(t *testing.T) {
			skipInGithubCiIfGhostscriptRequired(t, impl.RequiresGhostscript)

			ctx := context.Background()
			tempDir := t.TempDir()

			first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")
			output := filepath.Join(tempDir, "output.pdf")

			require.NoError(t, impl.Concat(ctx, []string{first}, output))

			text, err := pdfutils.Pdf2Text(ctx, output)
			require.NoError(t, err)
			require.Contains(t, text, "FirstDocument")
		})

		t.Run(impl.Name+"_two files keep the order", func(t *testing.T) {
			skipInGithubCiIfGhostscriptRequired(t, impl.RequiresGhostscript)

			ctx := context.Background()
			tempDir := t.TempDir()

			first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")
			second := writeConcatTestPdf(t, tempDir, "second.pdf", "SecondDocument")
			output := filepath.Join(tempDir, "output.pdf")

			require.NoError(t, impl.Concat(ctx, []string{first, second}, output))

			text, err := pdfutils.Pdf2Text(ctx, output)
			require.NoError(t, err)
			require.Contains(t, text, "FirstDocument")
			require.Contains(t, text, "SecondDocument")
			require.Less(t, strings.Index(text, "FirstDocument"), strings.Index(text, "SecondDocument"))
		})

		t.Run(impl.Name+"_reversed order is respected", func(t *testing.T) {
			skipInGithubCiIfGhostscriptRequired(t, impl.RequiresGhostscript)

			ctx := context.Background()
			tempDir := t.TempDir()

			first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")
			second := writeConcatTestPdf(t, tempDir, "second.pdf", "SecondDocument")
			third := writeConcatTestPdf(t, tempDir, "third.pdf", "ThirdDocument")
			output := filepath.Join(tempDir, "output.pdf")

			require.NoError(t, impl.Concat(ctx, []string{third, first, second}, output))

			text, err := pdfutils.Pdf2Text(ctx, output)
			require.NoError(t, err)
			require.Less(t, strings.Index(text, "ThirdDocument"), strings.Index(text, "FirstDocument"))
			require.Less(t, strings.Index(text, "FirstDocument"), strings.Index(text, "SecondDocument"))
		})

		t.Run(impl.Name+"_existing output is overwritten", func(t *testing.T) {
			skipInGithubCiIfGhostscriptRequired(t, impl.RequiresGhostscript)

			ctx := context.Background()
			tempDir := t.TempDir()

			first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")
			second := writeConcatTestPdf(t, tempDir, "second.pdf", "SecondDocument")
			output := filepath.Join(tempDir, "output.pdf")

			require.NoError(t, impl.Concat(ctx, []string{first, second}, output))
			require.NoError(t, impl.Concat(ctx, []string{second}, output))

			text, err := pdfutils.Pdf2Text(ctx, output)
			require.NoError(t, err)
			require.Contains(t, text, "SecondDocument")
			require.NotContains(t, text, "FirstDocument")
		})
	}
}

func Test_Concat_InvalidInput(t *testing.T) {
	for _, impl := range getConcatImplementations() {
		// The following tests are rejected by the shared parameter validation before Ghostscript is called.
		// They run without Ghostscript.
		t.Run(impl.Name+"_nil input paths", func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "output.pdf")

			require.Error(t, impl.Concat(context.Background(), nil, output))
		})

		t.Run(impl.Name+"_empty input path", func(t *testing.T) {
			output := filepath.Join(t.TempDir(), "output.pdf")

			require.Error(t, impl.Concat(context.Background(), []string{""}, output))
		})

		t.Run(impl.Name+"_empty output path", func(t *testing.T) {
			tempDir := t.TempDir()
			first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")

			require.Error(t, impl.Concat(context.Background(), []string{first}, ""))
		})

		t.Run(impl.Name+"_output path without pdf suffix", func(t *testing.T) {
			tempDir := t.TempDir()
			first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")

			require.Error(t, impl.Concat(context.Background(), []string{first}, filepath.Join(tempDir, "output.txt")))
		})

		t.Run(impl.Name+"_output path is also an input path", func(t *testing.T) {
			tempDir := t.TempDir()
			first := writeConcatTestPdf(t, tempDir, "first.pdf", "FirstDocument")

			require.Error(t, impl.Concat(context.Background(), []string{first}, first))
		})

		// This case reaches Ghostscript for the commandexecutor implementations.
		// Without Ghostscript the error would come from the missing tool and not from the missing input file.
		t.Run(impl.Name+"_not existing input file", func(t *testing.T) {
			skipInGithubCiIfGhostscriptRequired(t, impl.RequiresGhostscript)

			tempDir := t.TempDir()
			missing := filepath.Join(tempDir, "does-not-exist.pdf")

			require.Error(t, impl.Concat(context.Background(), []string{missing}, filepath.Join(tempDir, "output.pdf")))
		})
	}
}
