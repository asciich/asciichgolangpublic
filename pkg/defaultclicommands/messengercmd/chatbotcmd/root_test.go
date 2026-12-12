package chatbotcmd_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/messengercmd/chatbotcmd"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
)

func TestNewChatbotCmd(t *testing.T) {
	t.Run("command name", func(t *testing.T) {
		cmd := chatbotcmd.NewChatbotCmd()
		require.EqualValues(t, "chatbot", cmd.Name())
	})

	for _, name := range []string{"run-example", "run-ping"} {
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
	commands := map[string]func() interface {
		Name() string
	}{}
	_ = commands // Not used. The commands are listed explicitly below to keep the test simple.

	t.Run("run-example flags", func(t *testing.T) {
		cmd := chatbotcmd.NewRunExampleCmd()

		port := cmd.Flags().Lookup("port")
		require.NotNil(t, port)
		require.EqualValues(t, "8080", port.DefValue)

		metrics := cmd.Flags().Lookup("metrics")
		require.NotNil(t, metrics)
		require.EqualValues(t, "false", metrics.DefValue)

		require.NotNil(t, cmd.Flags().Lookup("zulip-token"))
	})

	t.Run("run-ping flags", func(t *testing.T) {
		cmd := chatbotcmd.NewRunPingCmd()

		port := cmd.Flags().Lookup("port")
		require.NotNil(t, port)
		require.EqualValues(t, "8080", port.DefValue)

		metrics := cmd.Flags().Lookup("metrics")
		require.NotNil(t, metrics)
		require.EqualValues(t, "false", metrics.DefValue)

		require.NotNil(t, cmd.Flags().Lookup("zulip-token"))
	})

	t.Run("default port is the default port of the options", func(t *testing.T) {
		require.EqualValues(t, 8080, chatbotutilsoptions.DefaultPort)
	})
}
