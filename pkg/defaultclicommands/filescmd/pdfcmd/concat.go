package pdfcmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewConcatCmd() *cobra.Command {
	const short = "Merge multiple PDF files into one PDF file."

	cmd := &cobra.Command{
		Use:   "concat <input-pdf-path> <input-pdf-path>...",
		Short: short,
		Long: short + `

The input PDF files are merged in the order given on the command line.
The output file must end with '.pdf' and must not be one of the input files.
An already existing output file is overwritten.

The merge is done natively. If the native merge fails (e.g. for PDF 1.5+ files with
compressed object streams) Ghostscript ('gs') is used as fallback. Ghostscript must be
installed for the fallback to work.

Usage:
    ` + os.Args[0] + ` files pdf concat --output <output-pdf-path> <input-pdf-path> <input-pdf-path>...

Usage example:
    ` + os.Args[0] + ` files pdf concat --output merged.pdf first.pdf second.pdf
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) < 2 {
				logging.LogFatal("Please specify at least two PDF files to merge.")
			}

			outputPath := mustutils.Must(cmd.Flags().GetString("output"))

			mustutils.Must0(pdfutils.Concat(ctx, args, outputPath))

			logging.LogGoodByCtxf(ctx, "Merged '%d' PDF files into '%s'.", len(args), outputPath)
		},
	}

	cmd.Flags().String("output", "", "Path of the merged PDF file to create. Must end with '.pdf'. An existing file is overwritten.")

	mustutils.Must0(cmd.MarkFlagRequired("output"))

	return cmd
}
