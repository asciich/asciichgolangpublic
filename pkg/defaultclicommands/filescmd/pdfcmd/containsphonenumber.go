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

func NewContainsPhoneNumberCmd() *cobra.Command {
	const short = "Check if a PDF file contains a phone number and print 'true' or 'false'."

	cmd := &cobra.Command{
		Use:   "contains-phonenumber <pdf-path>",
		Short: short,
		Long: short + `

Swiss phone numbers (e.g. '079 111 22 33' or '+41 79 111 22 33') and international
phone numbers of other European countries (e.g. '+49 170 1234567') are detected.

The result is printed to stdout. The exit code is 0 whether or not a phone number was found.
A non-zero exit code means the check itself failed, e.g. the file does not exist or is not a PDF.

Usage:
    ` + os.Args[0] + ` files pdf containsphonenumber <pdf-path>

Usage example:
    ` + os.Args[0] + ` files pdf containsphonenumber document.pdf
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 1 {
				logging.LogFatal("Please specify exactly one PDF file to check.")
			}

			pdfPath := args[0]

			containsPhoneNumber := mustutils.Must(pdfutils.ContainsPhoneNumber(ctx, pdfPath))

			fmt.Fprintln(cmd.OutOrStdout(), containsPhoneNumber)
		},
	}

	return cmd
}
