package logging_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/terminalcolors"
)

func Test_LogSettings(t *testing.T) {
	t.Run("enabled is always the inverse of disabled", func(t *testing.T) {
		for _, disabled := range []bool{true, false} {
			settings := logging.NewLogSettings()
			settings.SetColorDisabled(disabled)

			require.Equal(t, !settings.IsColorDisabled(), settings.IsColorEnabled())
			require.Equal(t, disabled, settings.GetColorDisabled())
		}
	})

	t.Run("SetColorEnabled is the inverse of SetColorDisabled", func(t *testing.T) {
		settings := logging.NewLogSettings()

		settings.SetColorEnabled(false)
		require.True(t, settings.GetColorDisabled())

		settings.SetColorEnabled(true)
		require.False(t, settings.GetColorDisabled())
	})

	t.Run("new settings have color enabled", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Color is not implemented on Windows.")
		}

		require.True(t, logging.NewLogSettings().IsColorEnabled())
	})

	t.Run("color is always disabled on windows", func(t *testing.T) {
		if runtime.GOOS != "windows" {
			t.Skip("Only relevant on Windows.")
		}

		settings := logging.NewLogSettings()
		settings.SetColorEnabled(true)

		require.True(t, settings.IsColorDisabled())
		require.False(t, settings.IsColorEnabled())
	})
}

func Test_LogColors(t *testing.T) {
	t.Run("colors are used if enabled", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("Color is not implemented on Windows.")
		}

		logging.LogTurnOnColorOutput()
		defer logging.LogTurnOnColorOutput()
		emitted := captureLog(t)

		logging.LogError("e")
		logging.LogWarn("w")
		logging.LogChanged("c")
		logging.LogGood("g")

		require.Equal(
			t,
			[]string{
				terminalcolors.CODE_RED + "e" + terminalcolors.CODE_NO_COLOR,
				terminalcolors.CODE_YELLOW + "w" + terminalcolors.CODE_NO_COLOR,
				terminalcolors.CODE_MANGENTA + "c" + terminalcolors.CODE_NO_COLOR,
				terminalcolors.CODE_GREEN + "g" + terminalcolors.CODE_NO_COLOR,
			},
			*emitted,
		)
	})

	t.Run("no colors are used if disabled", func(t *testing.T) {
		logging.LogTurnOfColorOutput()
		defer logging.LogTurnOnColorOutput()
		emitted := captureLog(t)

		logging.LogError("e")
		logging.LogWarn("w")
		logging.LogChanged("c")
		logging.LogGood("g")

		require.Equal(t, []string{"e", "w", "c", "g"}, *emitted)
	})
}
