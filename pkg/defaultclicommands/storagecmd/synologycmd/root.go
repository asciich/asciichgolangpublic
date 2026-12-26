package synologycmd

import (
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/storagecmd/synologycmd/synologynascmd"
)

func NewSynologyCmd() *cobra.Command {
	const short = "Synology related commands."

	cmd := &cobra.Command{
		Use:   "synology",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` storage synology <nas> [flags]
`,
	}

	cmd.AddCommand(
		synologynascmd.NewNasCmd(),
	)

	return cmd
}
