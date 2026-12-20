package smartcmd_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/storagecmd/smartcmd"
)

var thresholdFlags = []string{
	"max-reallocated-sectors",
	"max-uncorrectable-errors",
	"min-available-spare-percent",
	"max-wear-percent",
	"max-temperature-celsius",
}

var exportFlags = []string{
	"listen-address",
	"port",
	"metrics-path",
	"refresh-interval",
}

func Test_NewSmartCmd_Subcommands(t *testing.T) {
	cmd := smartcmd.NewSmartCmd()

	require.EqualValues(t, "smart", cmd.Name())

	names := []string{}
	for _, subCommand := range cmd.Commands() {
		names = append(names, subCommand.Name())
	}
	sort.Strings(names)

	require.EqualValues(t, []string{"export", "is-device-ok", "read"}, names)
}

func Test_NewSmartCmd_Flags(t *testing.T) {
	cmd := smartcmd.NewSmartCmd()

	t.Run("is-device-ok has the threshold flags", func(t *testing.T) {
		subCommand, _, err := cmd.Find([]string{"is-device-ok"})
		require.NoError(t, err)

		for _, flag := range thresholdFlags {
			require.NotNil(t, subCommand.Flags().Lookup(flag), "flag '%s' is missing", flag)
		}
	})

	t.Run("read has no export flags", func(t *testing.T) {
		subCommand, _, err := cmd.Find([]string{"read"})
		require.NoError(t, err)

		for _, flag := range exportFlags {
			require.Nil(t, subCommand.Flags().Lookup(flag), "flag '%s' must not exist", flag)
		}
	})

	t.Run("export has the device, all, export and threshold flags", func(t *testing.T) {
		subCommand, _, err := cmd.Find([]string{"export"})
		require.NoError(t, err)

		require.NotNil(t, subCommand.Flags().Lookup("device"))
		require.NotNil(t, subCommand.Flags().Lookup("all"))

		for _, flag := range append(append([]string{}, exportFlags...), thresholdFlags...) {
			require.NotNil(t, subCommand.Flags().Lookup(flag), "flag '%s' is missing", flag)
		}
	})

	t.Run("device flag is not required since --all is an alternative", func(t *testing.T) {
		subCommand, _, err := cmd.Find([]string{"export"})
		require.NoError(t, err)

		deviceFlag := subCommand.Flags().Lookup("device")
		require.NotNil(t, deviceFlag)

		_, isRequired := deviceFlag.Annotations[cobraRequiredAnnotation]
		require.False(t, isRequired)
	})

	t.Run("export-all subcommand does not exist anymore", func(t *testing.T) {
		for _, subCommand := range cmd.Commands() {
			require.NotEqual(t, "export-all", subCommand.Name())
		}
	})
}

// Annotation key set by cobra's MarkFlagRequired.
const cobraRequiredAnnotation = "cobra_annotation_bash_completion_one_required_flag"
