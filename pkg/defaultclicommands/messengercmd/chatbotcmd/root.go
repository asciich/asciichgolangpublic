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
    ` + os.Args[0] + ` messenger chatbot <run-example|run-ping|run-ollama-prompt> [flags]
`,
	}

	cmd.AddCommand(
		NewRunExampleCmd(),
		NewRunPingCmd(),
		NewRunOllamaPromptCmd(),
	)

	return cmd
}
