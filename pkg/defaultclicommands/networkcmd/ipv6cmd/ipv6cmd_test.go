package ipv6cmd_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/networkcmd/ipv6cmd"
)

func Test_NewIpv6Cmd(t *testing.T) {
	t.Run("provides the subcommands", func(t *testing.T) {
		cmd := ipv6cmd.NewIpv6Cmd()
		require.Equal(t, "ipv6", cmd.Use)

		names := []string{}
		for _, sub := range cmd.Commands() {
			names = append(names, sub.Name())
		}

		require.ElementsMatch(t, []string{"is-enabled", "enable", "disable"}, names)
	})

	t.Run("disable has a persistent flag which defaults to false", func(t *testing.T) {
		cmd := ipv6cmd.NewDisableCmd()

		flag := cmd.Flags().Lookup("persistent")
		require.NotNil(t, flag)
		require.Equal(t, "bool", flag.Value.Type())
		require.Equal(t, "false", flag.DefValue)
	})

	t.Run("enable has a persistent flag which defaults to false", func(t *testing.T) {
		cmd := ipv6cmd.NewEnableCmd()

		flag := cmd.Flags().Lookup("persistent")
		require.NotNil(t, flag)
		require.Equal(t, "bool", flag.Value.Type())
		require.Equal(t, "false", flag.DefValue)
	})

	t.Run("is-enabled has no persistent flag", func(t *testing.T) {
		require.Nil(t, ipv6cmd.NewIsEnabledCmd().Flags().Lookup("persistent"))
	})
}

func Test_NewIpv6Cmd_rejectsArguments(t *testing.T) {
	// The argument validation happens before Run, so nothing is read or changed on the host.
	for _, args := range [][]string{{"is-enabled", "unexpected"}, {"enable", "unexpected"}, {"disable", "unexpected"}} {
		t.Run(args[0]+" with an argument", func(t *testing.T) {
			cmd := ipv6cmd.NewIpv6Cmd()
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			cmd.SetArgs(args)

			require.Error(t, cmd.Execute())
		})
	}
}
