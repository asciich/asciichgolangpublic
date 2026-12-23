package defaultclicommands_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
)

// newRootCmdWithProbe creates a root command with the default commands and an additional "probe" command.
// The probe command stores if the JSON logging was enabled while it was running.
//
// LOG_FORMAT is cleared so the tests do not depend on the environment of the developer or the CI.
// A test which needs a value sets it with t.Setenv after calling this function.
func newRootCmdWithProbe(t *testing.T, jsonEnabledInProbe *bool) *cobra.Command {
	t.Helper()

	t.Setenv(logging.EnvironmentVariableLogFormat, "")

	rootCmd := &cobra.Command{
		Use:           "test",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	require.NoError(t, defaultclicommands.AddDefaultCommands(rootCmd))

	rootCmd.AddCommand(&cobra.Command{
		Use: "probe",
		Run: func(cmd *cobra.Command, args []string) {
			*jsonEnabledInProbe = logging.IsJsonLoggingEnabled()
		},
	})

	// The cobra initializers are global. Reset the flag at the end so this root command
	// does not enable the JSON logging for the root commands of other tests.
	t.Cleanup(func() {
		require.NoError(t, rootCmd.PersistentFlags().Set("log-json", "false"))
	})

	return rootCmd
}

func Test_LogJsonFlag(t *testing.T) {
	t.Run("flag is registered next to verbose and disabled by default", func(t *testing.T) {
		jsonEnabled := false
		rootCmd := newRootCmdWithProbe(t, &jsonEnabled)

		logJsonFlag := rootCmd.PersistentFlags().Lookup("log-json")
		require.NotNil(t, logJsonFlag)
		require.Equal(t, "false", logJsonFlag.DefValue)
		require.Contains(t, logJsonFlag.Usage, "LOG_FORMAT")

		require.NotNil(t, rootCmd.PersistentFlags().Lookup("verbose"))
	})

	t.Run("json logging stays disabled without the flag", func(t *testing.T) {
		defer logging.DisableJsonLogging()
		logging.DisableJsonLogging()

		jsonEnabled := false
		rootCmd := newRootCmdWithProbe(t, &jsonEnabled)
		rootCmd.SetArgs([]string{"probe"})

		require.NoError(t, rootCmd.Execute())
		require.False(t, jsonEnabled)
	})

	t.Run("json logging is enabled by the flag", func(t *testing.T) {
		defer logging.DisableJsonLogging()
		logging.DisableJsonLogging()

		jsonEnabled := false
		rootCmd := newRootCmdWithProbe(t, &jsonEnabled)
		rootCmd.SetArgs([]string{"--log-json", "probe"})

		require.NoError(t, rootCmd.Execute())
		require.True(t, jsonEnabled)
	})

	t.Run("json logging is enabled by the flag behind the subcommand", func(t *testing.T) {
		defer logging.DisableJsonLogging()
		logging.DisableJsonLogging()

		jsonEnabled := false
		rootCmd := newRootCmdWithProbe(t, &jsonEnabled)
		rootCmd.SetArgs([]string{"probe", "--log-json"})

		require.NoError(t, rootCmd.Execute())
		require.True(t, jsonEnabled)
	})
}

func Test_LogFormatEnvironmentVariable(t *testing.T) {
	t.Run("LOG_FORMAT=json enables the json logging without the flag", func(t *testing.T) {
		defer logging.DisableJsonLogging()
		logging.DisableJsonLogging()

		jsonEnabled := false
		rootCmd := newRootCmdWithProbe(t, &jsonEnabled)
		t.Setenv(logging.EnvironmentVariableLogFormat, "json")
		rootCmd.SetArgs([]string{"probe"})

		require.NoError(t, rootCmd.Execute())
		require.True(t, jsonEnabled)
	})

	t.Run("LOG_FORMAT=text keeps the text logging", func(t *testing.T) {
		defer logging.DisableJsonLogging()
		logging.DisableJsonLogging()

		jsonEnabled := false
		rootCmd := newRootCmdWithProbe(t, &jsonEnabled)
		t.Setenv(logging.EnvironmentVariableLogFormat, "text")
		rootCmd.SetArgs([]string{"probe"})

		require.NoError(t, rootCmd.Execute())
		require.False(t, jsonEnabled)
	})

	t.Run("the flag enables the json logging even if LOG_FORMAT=text", func(t *testing.T) {
		defer logging.DisableJsonLogging()
		logging.DisableJsonLogging()

		jsonEnabled := false
		rootCmd := newRootCmdWithProbe(t, &jsonEnabled)
		t.Setenv(logging.EnvironmentVariableLogFormat, "text")
		rootCmd.SetArgs([]string{"--log-json", "probe"})

		require.NoError(t, rootCmd.Execute())
		require.True(t, jsonEnabled)
	})

	// An unsupported value is not tested here: the command fails fast and terminates the process.
	// The error itself is tested in the logging package.
}
