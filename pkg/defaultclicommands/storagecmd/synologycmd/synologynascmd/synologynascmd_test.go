package synologynascmd_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/storagecmd/synologycmd/synologynascmd"
)

func Test_NewNasCmd_InsecureFlag(t *testing.T) {
	t.Run("the nas command has the persistent insecure flag", func(t *testing.T) {
		cmd := synologynascmd.NewNasCmd()

		flag := cmd.PersistentFlags().Lookup("insecure")
		require.NotNil(t, flag)
		require.EqualValues(t, "false", flag.DefValue)
	})

	t.Run("every subcommand inherits the insecure flag", func(t *testing.T) {
		cmd := synologynascmd.NewNasCmd()

		require.NotEmpty(t, cmd.Commands())

		for _, subCommand := range cmd.Commands() {
			require.NotNil(t, subCommand.InheritedFlags().Lookup("insecure"), "subcommand '%s' does not inherit the flag '--insecure'", subCommand.Name())
		}
	})

	t.Run("get-version accepts the insecure flag", func(t *testing.T) {
		cmd := synologynascmd.NewNasCmd()

		subCommand, _, err := cmd.Find([]string{"get-version"})
		require.NoError(t, err)

		err = subCommand.ParseFlags([]string{"--insecure"})
		require.NoError(t, err)

		value, err := subCommand.Flags().GetBool("insecure")
		require.NoError(t, err)
		require.True(t, value)
	})
}
