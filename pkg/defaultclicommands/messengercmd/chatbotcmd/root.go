package chatbotcmd

import (
	"os"

	"github.com/spf13/cobra"
)

func NewChatbotCmd() *cobra.Command {
	const short = "Run a simple stateless chatbot."

	cmd := &cobra.Command{
		Use:   "chatbot",
		Short: short,
		Long: short + `

Usage:
    ` + os.Args[0] + ` messenger chatbot <run> [flags]
`,
	}

	cmd.AddCommand(
		NewRunCmd(),
	)

	return cmd
}
