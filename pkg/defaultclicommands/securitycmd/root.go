package securitycmd

import (
	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/securitycmd/cvecmd"
)

func NewSecurityCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "security",
		Short: "Security related commands",
	}

	cmd.AddCommand(
		cvecmd.NewCveCmd(),
	)

	return cmd
}
