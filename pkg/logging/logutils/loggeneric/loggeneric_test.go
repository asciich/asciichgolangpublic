package loggeneric_test

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/loggeneric"
)

func TestLog_SetPriority(t *testing.T) {
	t.Run("14 is facility 1 and severity 6", func(t *testing.T) {
		log := &loggeneric.Log{}
		require.NoError(t, log.SetPriority(14))

		require.NotNil(t, log.Facility)
		require.NotNil(t, log.Severity)
		require.Equal(t, 1, *log.Facility)
		require.Equal(t, 6, *log.Severity)
		require.Equal(t, "info", log.SeverityName)
		require.Equal(t, loggeneric.LevelInfo, log.Level)
	})

	t.Run("165 is facility 20 and severity 5", func(t *testing.T) {
		log := &loggeneric.Log{}
		require.NoError(t, log.SetPriority(165))

		require.Equal(t, 20, *log.Facility)
		require.Equal(t, 5, *log.Severity)
		require.Equal(t, "notice", log.SeverityName)
	})

	t.Run("0 is facility 0 and severity 0 and still set", func(t *testing.T) {
		log := &loggeneric.Log{}
		require.NoError(t, log.SetPriority(0))

		require.NotNil(t, log.Facility)
		require.NotNil(t, log.Severity)
		require.Equal(t, 0, *log.Facility)
		require.Equal(t, 0, *log.Severity)
		require.Equal(t, loggeneric.LevelCritical, log.Level)
	})

	t.Run("levels", func(t *testing.T) {
		expected := map[int]string{
			3: loggeneric.LevelError,
			4: loggeneric.LevelWarning,
			7: loggeneric.LevelDebug,
		}

		for severity, level := range expected {
			log := &loggeneric.Log{}
			require.NoError(t, log.SetPriority(severity))
			require.Equal(t, level, log.Level)
		}
	})

	t.Run("192 is invalid", func(t *testing.T) {
		log := &loggeneric.Log{}
		require.Error(t, log.SetPriority(192))
		require.Nil(t, log.Facility)
	})

	t.Run("negative is invalid", func(t *testing.T) {
		log := &loggeneric.Log{}
		require.Error(t, log.SetPriority(-1))
	})
}

func TestLog_ToJsonLine(t *testing.T) {
	t.Run("exactly one line ending with newline", func(t *testing.T) {
		log := &loggeneric.Log{
			Format:  loggeneric.FormatUnknown,
			Message: "line1\nline2",
			Raw:     "line1\nline2",
		}

		line, err := log.ToJsonLine()
		require.NoError(t, err)

		require.True(t, strings.HasSuffix(string(line), "\n"))
		require.Equal(t, 1, strings.Count(string(line), "\n"))
	})

	t.Run("received_log is true", func(t *testing.T) {
		receivedAt := time.Now()
		log := &loggeneric.Log{
			ReceivedLog: true,
			ReceivedAt:  &receivedAt,
			Format:      loggeneric.FormatRfc5424,
			Message:     "hello",
			Raw:         "hello",
		}

		line, err := log.ToJsonLine()
		require.NoError(t, err)

		decoded := map[string]any{}
		require.NoError(t, json.Unmarshal(line, &decoded))
		require.Equal(t, true, decoded["received_log"])
		require.Equal(t, "hello", decoded["msg"])
	})

	t.Run("html characters are not escaped", func(t *testing.T) {
		log := &loggeneric.Log{Format: loggeneric.FormatUnknown, Message: "<14>x", Raw: "<14>x"}

		line, err := log.ToJsonLine()
		require.NoError(t, err)
		require.Contains(t, string(line), "<14>x")
	})

	t.Run("nil log", func(t *testing.T) {
		var log *loggeneric.Log
		_, err := log.ToJsonLine()
		require.Error(t, err)
	})
}
