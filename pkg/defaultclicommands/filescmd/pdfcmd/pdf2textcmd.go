package pdfcmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/fileformats/pdfutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewPdf2TextCmd() *cobra.Command {
	const short = "Read a PDF file and print its content as plain text."

	cmd := &cobra.Command{
		Use:   "pdf2text <pdf-path>",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` files pdf pdf2text <pdf-path>

Usage example:
    ` + os.Args[0] + ` files pdf pdf2text document.pdf
    ` + os.Args[0] + ` files pdf pdf2text document.pdf > document.txt
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 1 {
				logging.LogFatal("Please specify exactly one PDF file to read.")
			}

			pdfPath := args[0]

			text := mustutils.Must(pdfutils.Pdf2Text(ctx, pdfPath))

			fmt.Fprintln(cmd.OutOrStdout(), text)
		},
	}

	return cmd
}
