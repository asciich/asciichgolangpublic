package chatbotcmd_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/messengercmd/chatbotcmd"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
)

func TestNewChatbotCmd(t *testing.T) {
	t.Run("command name", func(t *testing.T) {
		cmd := chatbotcmd.NewChatbotCmd()
		require.EqualValues(t, "chatbot", cmd.Name())
	})

	for _, name := range []string{"run-example", "run-ping", "run-ollama-prompt"} {
		t.Run(name+" subcommand is registered", func(t *testing.T) {
			cmd := chatbotcmd.NewChatbotCmd()

			subCmd, _, err := cmd.Find([]string{name})
			require.NoError(t, err)
			require.EqualValues(t, name, subCmd.Name())
		})
	}

	t.Run("the old run subcommand is gone", func(t *testing.T) {
		cmd := chatbotcmd.NewChatbotCmd()

		for _, subCmd := range cmd.Commands() {
			require.NotEqual(t, "run", subCmd.Name())
		}
	})
}

func TestRunCmdFlags(t *testing.T) {
	commands := map[string]*cobra.Command{
		"run-example":       chatbotcmd.NewRunExampleCmd(),
		"run-ping":          chatbotcmd.NewRunPingCmd(),
		"run-ollama-prompt": chatbotcmd.NewRunOllamaPromptCmd(),
	}

	for name, cmd := range commands {
		t.Run(name+" has the common flags", func(t *testing.T) {
			port := cmd.Flags().Lookup("port")
			require.NotNil(t, port)
			require.EqualValues(t, "8080", port.DefValue)

			metrics := cmd.Flags().Lookup("metrics")
			require.NotNil(t, metrics)
			require.EqualValues(t, "false", metrics.DefValue)

			require.NotNil(t, cmd.Flags().Lookup("zulip-token"))
			require.NotNil(t, cmd.Flags().Lookup("zulip-url"))
			require.NotNil(t, cmd.Flags().Lookup("zulip-api-key"))
		})
	}

	t.Run("run-ollama-prompt has the ollama flags", func(t *testing.T) {
		cmd := commands["run-ollama-prompt"]
		require.NotNil(t, cmd.Flags().Lookup("host"))
		require.NotNil(t, cmd.Flags().Lookup("model"))
	})

	t.Run("default port is the default port of the options", func(t *testing.T) {
		require.EqualValues(t, 8080, chatbotutilsoptions.DefaultPort)
	})
}
