package filescmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/filescmd/mp3cmd"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/filescmd/pdfcmd"
)

func NewFilesCmd() *cobra.Command {
	const short = "File and directory related commands"

	cmd := &cobra.Command{
		Use:   "files",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` files files`,
	}

	cmd.AddCommand(
		NewListCmd(),
		NewMkdirCmd(),
		mp3cmd.NewMp3Cmd(),
		pdfcmd.NewPdfCmd(),
	)

	return cmd
}
