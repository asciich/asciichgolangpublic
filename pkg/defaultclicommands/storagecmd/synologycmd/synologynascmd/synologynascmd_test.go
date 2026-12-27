package synologynascmd_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/storagecmd/synologycmd/synologynascmd"
)

// The flags every subcommand connecting to the NAS must inherit.
var connectionFlags = []string{"insecure", "session"}

// The names of all subcommands in alphabetical order.
var subcommandNames = []string{
	"get-available-version",
	"get-model-name",
	"get-serial-number",
	"get-server-name",
	"get-uptime-seconds",
	"get-version",
	"is-update-available",
}

func Test_NewNasCmd_Subcommands(t *testing.T) {
	cmd := synologynascmd.NewNasCmd()

	require.EqualValues(t, "nas", cmd.Name())

	names := []string{}
	for _, subCommand := range cmd.Commands() {
		names = append(names, subCommand.Name())
	}
	sort.Strings(names)

	require.EqualValues(t, subcommandNames, names)
}

func Test_NewNasCmd_ConnectionFlags(t *testing.T) {
	t.Run("the nas command has the persistent connection flags", func(t *testing.T) {
		cmd := synologynascmd.NewNasCmd()

		for _, name := range connectionFlags {
			require.NotNil(t, cmd.PersistentFlags().Lookup(name), "flag '--%s' is missing", name)
		}
	})

	t.Run("insecure defaults to false", func(t *testing.T) {
		cmd := synologynascmd.NewNasCmd()

		require.EqualValues(t, "false", cmd.PersistentFlags().Lookup("insecure").DefValue)
	})

	t.Run("session defaults to empty which means automatic detection", func(t *testing.T) {
		cmd := synologynascmd.NewNasCmd()

		require.EqualValues(t, "", cmd.PersistentFlags().Lookup("session").DefValue)
	})

	t.Run("every subcommand inherits the connection flags", func(t *testing.T) {
		cmd := synologynascmd.NewNasCmd()

		require.NotEmpty(t, cmd.Commands())

		for _, subCommand := range cmd.Commands() {
			for _, name := range connectionFlags {
				require.NotNil(t, subCommand.InheritedFlags().Lookup(name), "subcommand '%s' does not inherit the flag '--%s'", subCommand.Name(), name)
			}
		}
	})

	t.Run("every subcommand accepts the connection flags", func(t *testing.T) {
		for _, name := range subcommandNames {
			cmd := synologynascmd.NewNasCmd()

			subCommand, _, err := cmd.Find([]string{name})
			require.NoError(t, err)
			require.EqualValues(t, name, subCommand.Name())

			err = subCommand.ParseFlags([]string{"--insecure", "--session", "Core"})
			require.NoError(t, err, "subcommand '%s'", name)

			insecure, err := subCommand.Flags().GetBool("insecure")
			require.NoError(t, err)
			require.True(t, insecure, "subcommand '%s'", name)

			session, err := subCommand.Flags().GetString("session")
			require.NoError(t, err)
			require.EqualValues(t, "Core", session, "subcommand '%s'", name)
		}
	})
}
