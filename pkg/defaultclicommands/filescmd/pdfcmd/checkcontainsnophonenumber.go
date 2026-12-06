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

func NewCheckContainsNoPhoneNumbersCmd() *cobra.Command {
	const short = "Check that a PDF file contains no phone number. Exits with a non-zero exit code if a phone number is found."

	cmd := &cobra.Command{
		Use:   "check-contains-no-phone-numbers <pdf-path>",
		Short: short,
		Long: short + `

Swiss phone numbers (e.g. '079 111 22 33' or '+41 79 111 22 33') and international
phone numbers of other European countries (e.g. '+49 170 1234567') are detected.

Exit codes:
    0: The PDF contains no phone number.
    non-zero: The PDF contains a phone number or the check itself failed (e.g. the file does not exist or is not a PDF).

Usage:
    ` + os.Args[0] + ` files pdf check-contains-no-phone-numbers <pdf-path>

Usage example:
    ` + os.Args[0] + ` files pdf check-contains-no-phone-numbers document.pdf
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 1 {
				logging.LogFatal("Please specify exactly one PDF file to check.")
			}

			pdfPath := args[0]

			containsPhoneNumber := mustutils.Must(pdfutils.ContainsPhoneNumber(ctx, pdfPath))

			if containsPhoneNumber {
				logging.LogFatal(fmt.Sprintf("The PDF '%s' contains a phone number.", pdfPath))
			}

			logging.LogGoodByCtxf(ctx, "The PDF '%s' contains no phone number.", pdfPath)
		},
	}

	return cmd
}
