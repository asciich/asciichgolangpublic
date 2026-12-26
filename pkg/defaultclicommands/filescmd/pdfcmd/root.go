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
    ` + os.Args[0] + ` files pdf <check-contains-no-phone-numbers|concat|contains-phonenumber|pdf2text> [flags]
`,
	}

	cmd.AddCommand(
		NewCheckContainsNoPhoneNumbersCmd(),
		NewConcatCmd(),
		NewContainsPhoneNumberCmd(),
		NewPdf2TextCmd(),
	)

	return cmd
}
