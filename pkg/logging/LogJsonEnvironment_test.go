package logging_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
)

func Test_EnableJsonLoggingByEnvironment(t *testing.T) {
	t.Run("name of the environment variable", func(t *testing.T) {
		require.Equal(t, "LOG_FORMAT", logging.EnvironmentVariableLogFormat)
	})

	t.Run("unset variable changes nothing", func(t *testing.T) {
		// t.Setenv registers the restore of the original value. Afterwards the variable is removed.
		t.Setenv(logging.EnvironmentVariableLogFormat, "")
		require.NoError(t, os.Unsetenv(logging.EnvironmentVariableLogFormat))
		t.Cleanup(logging.DisableJsonLogging)

		require.NoError(t, logging.EnableJsonLoggingByEnvironment())
		require.False(t, logging.IsJsonLoggingEnabled())
	})

	t.Run("empty variable changes nothing", func(t *testing.T) {
		t.Setenv(logging.EnvironmentVariableLogFormat, "")
		t.Cleanup(logging.DisableJsonLogging)

		require.NoError(t, logging.EnableJsonLoggingByEnvironment())
		require.False(t, logging.IsJsonLoggingEnabled())
	})

	for _, value := range []string{"json", "JSON", "Json", "  json  "} {
		t.Run("value '"+value+"' enables the json logging", func(t *testing.T) {
			t.Setenv(logging.EnvironmentVariableLogFormat, value)
			t.Cleanup(logging.DisableJsonLogging)
			logging.DisableJsonLogging()

			require.NoError(t, logging.EnableJsonLoggingByEnvironment())
			require.True(t, logging.IsJsonLoggingEnabled())
		})
	}

	t.Run("text keeps the text logging", func(t *testing.T) {
		t.Setenv(logging.EnvironmentVariableLogFormat, "text")
		t.Cleanup(logging.DisableJsonLogging)
		logging.DisableJsonLogging()

		require.NoError(t, logging.EnableJsonLoggingByEnvironment())
		require.False(t, logging.IsJsonLoggingEnabled())
	})

	t.Run("text never disables an already enabled json logging", func(t *testing.T) {
		t.Setenv(logging.EnvironmentVariableLogFormat, "text")
		buffer := enableJsonLoggingToBuffer(t)

		require.NoError(t, logging.EnableJsonLoggingByEnvironment())
		require.True(t, logging.IsJsonLoggingEnabled())

		logging.LogInfo("still json")
		require.Len(t, parseJsonLines(t, buffer), 1)
	})

	t.Run("json keeps the writer of an already enabled json logging", func(t *testing.T) {
		t.Setenv(logging.EnvironmentVariableLogFormat, "json")
		buffer := enableJsonLoggingToBuffer(t)

		require.NoError(t, logging.EnableJsonLoggingByEnvironment())

		logging.LogInfo("same writer")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)
		require.Equal(t, "same writer", entries[0]["msg"])
	})

	t.Run("invalid value returns an error and changes nothing", func(t *testing.T) {
		t.Setenv(logging.EnvironmentVariableLogFormat, "yaml")
		t.Cleanup(logging.DisableJsonLogging)
		logging.DisableJsonLogging()

		err := logging.EnableJsonLoggingByEnvironment()

		require.Error(t, err)
		require.ErrorIs(t, err, logging.ErrInvalidLogFormat)
		require.Contains(t, err.Error(), "LOG_FORMAT")
		require.Contains(t, err.Error(), "yaml")
		require.False(t, logging.IsJsonLoggingEnabled())
	})

	t.Run("invalid value does not disable an already enabled json logging", func(t *testing.T) {
		t.Setenv(logging.EnvironmentVariableLogFormat, "yaml")
		enableJsonLoggingToBuffer(t)

		require.ErrorIs(t, logging.EnableJsonLoggingByEnvironment(), logging.ErrInvalidLogFormat)
		require.True(t, logging.IsJsonLoggingEnabled())
	})

	t.Run("the package does not read the environment implicitly", func(t *testing.T) {
		t.Setenv(logging.EnvironmentVariableLogFormat, "json")
		t.Cleanup(logging.DisableJsonLogging)
		logging.DisableJsonLogging()

		emitted := captureLog(t)
		logging.LogInfo("text")

		require.False(t, logging.IsJsonLoggingEnabled())
		require.Equal(t, []string{"text"}, *emitted)
	})
}
