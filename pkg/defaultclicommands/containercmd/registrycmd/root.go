package registrycmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewRegistryCmd() *cobra.Command {
	const short = "Work with container registries."

	cmd := &cobra.Command{
		Use:   "registry",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` container registry <get-newest-version-pinned-image-identifier> [flags]
`,
	}

	cmd.AddCommand(
		NewGetNewestVersionPinnedImageIdentifierCmd(),
	)

	return cmd
}
