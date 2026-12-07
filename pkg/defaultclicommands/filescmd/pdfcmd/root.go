package pdfcmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewPdfCmd() *cobra.Command {
	const short = "Work with PDF files."

	cmd := &cobra.Command{
		Use:   "pdf",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` files pdf <pdf2text> [flags]
`,
	}

	cmd.AddCommand(
		NewCheckContainsNoPhoneNumbersCmd(),
		NewContainsPhoneNumberCmd(),
		NewPdf2TextCmd(),
	)

	return cmd
}
