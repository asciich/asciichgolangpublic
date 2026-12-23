package logging_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
)

// enableJsonLoggingToBuffer enables the JSON logging and returns the buffer receiving the output.
// The JSON logging is disabled again at the end of the test.
func enableJsonLoggingToBuffer(t *testing.T) *bytes.Buffer {
	t.Helper()

	buffer := &bytes.Buffer{}
	require.NoError(t, logging.EnableJsonLoggingToWriter(buffer))
	t.Cleanup(logging.DisableJsonLogging)

	return buffer
}

// parseJsonLines validates every line of the buffer is a valid JSON object and returns the parsed objects.
func parseJsonLines(t *testing.T, buffer *bytes.Buffer) []map[string]any {
	t.Helper()

	ret := []map[string]any{}

	output := buffer.String()
	if output == "" {
		return ret
	}

	require.True(t, strings.HasSuffix(output, "\n"), "every line must be terminated by a newline")

	for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
		entry := map[string]any{}
		require.NoError(t, json.Unmarshal([]byte(line), &entry), "invalid JSON line: %s", line)
		ret = append(ret, entry)
	}

	return ret
}

func Test_JsonLogging_EnableDisable(t *testing.T) {
	t.Run("disabled by default", func(t *testing.T) {
		require.False(t, logging.IsJsonLoggingEnabled())
	})

	t.Run("nil writer returns an error and does not enable", func(t *testing.T) {
		require.Error(t, logging.EnableJsonLoggingToWriter(nil))
		require.False(t, logging.IsJsonLoggingEnabled())
	})

	t.Run("enable and disable are idempotent", func(t *testing.T) {
		defer logging.DisableJsonLogging()

		enableJsonLoggingToBuffer(t)
		require.True(t, logging.IsJsonLoggingEnabled())

		enableJsonLoggingToBuffer(t)
		require.True(t, logging.IsJsonLoggingEnabled())

		logging.DisableJsonLogging()
		require.False(t, logging.IsJsonLoggingEnabled())

		logging.DisableJsonLogging()
		require.False(t, logging.IsJsonLoggingEnabled())
	})

	t.Run("disable returns to text logging", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		logging.DisableJsonLogging()
		emitted := captureLog(t)

		logging.LogInfo("text")

		require.Equal(t, []string{"text"}, *emitted)
		require.Equal(t, "", buffer.String())
	})
}

func Test_JsonLogging_Levels(t *testing.T) {
	tests := []struct {
		name    string
		logFunc func()
		message string
		level   string
		event   string
	}{
		{"Log", func() { logging.Log("m") }, "m", "info", ""},
		{"LogBold", func() { logging.LogBold("m") }, "m", "info", ""},
		{"LogInfo", func() { logging.LogInfo("m") }, "m", "info", ""},
		{"LogInfof", func() { logging.LogInfof("m %d", 1) }, "m 1", "info", ""},
		{"LogGood", func() { logging.LogGood("m") }, "m", "info", "good"},
		{"LogGoodf", func() { logging.LogGoodf("m %d", 1) }, "m 1", "info", "good"},
		{"LogChanged", func() { logging.LogChanged("m") }, "m", "info", "changed"},
		{"LogChangedf", func() { logging.LogChangedf("m %d", 1) }, "m 1", "info", "changed"},
		{"LogWarn", func() { logging.LogWarn("m") }, "m", "warn", ""},
		{"LogWarnf", func() { logging.LogWarnf("m %d", 1) }, "m 1", "warn", ""},
		{"LogError", func() { logging.LogError("m") }, "m", "error", ""},
		{"LogErrorf", func() { logging.LogErrorf("m %d", 1) }, "m 1", "error", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			buffer := enableJsonLoggingToBuffer(t)

			tt.logFunc()

			entries := parseJsonLines(t, buffer)
			require.Len(t, entries, 1)

			entry := entries[0]
			require.Equal(t, tt.level, entry["level"])
			require.Equal(t, tt.message, entry["msg"])
			require.Contains(t, entry, "time")

			if tt.event == "" {
				require.NotContains(t, entry, "event")
			} else {
				require.Equal(t, tt.event, entry["event"])
			}
		})
	}
}

func Test_JsonLogging_Time(t *testing.T) {
	t.Run("time is RFC 3339 in UTC", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)

		logging.LogInfo("m")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)

		timeString, ok := entries[0]["time"].(string)
		require.True(t, ok)
		require.True(t, strings.HasSuffix(timeString, "Z"), "time must be in UTC: %s", timeString)

		parsed, err := time.Parse(time.RFC3339Nano, timeString)
		require.NoError(t, err)
		require.WithinDuration(t, time.Now(), parsed, time.Minute)
	})
}

func Test_JsonLogging_NoColorCodes(t *testing.T) {
	t.Run("no color codes even if color is enabled", func(t *testing.T) {
		logging.LogTurnOnColorOutput()
		defer logging.LogTurnOnColorOutput()
		buffer := enableJsonLoggingToBuffer(t)

		logging.LogError("e")
		logging.LogWarn("w")
		logging.LogChanged("c")
		logging.LogGood("g")

		require.NotContains(t, buffer.String(), "\x1b")
		require.NotContains(t, buffer.String(), "\\u001b")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 4)
		require.Equal(t, "e", entries[0]["msg"])
		require.Equal(t, "w", entries[1]["msg"])
		require.Equal(t, "c", entries[2]["msg"])
		require.Equal(t, "g", entries[3]["msg"])
	})
}

func Test_JsonLogging_SpecialCharacters(t *testing.T) {
	t.Run("multi-line message with quotes is one valid line", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		message := "line1\nline2 \"quoted\" \\ end"

		logging.LogInfo(message)

		require.Equal(t, 1, strings.Count(buffer.String(), "\n"))

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)
		require.Equal(t, message, entries[0]["msg"])
	})
}

func Test_JsonLogging_ContextFunctions(t *testing.T) {
	t.Run("verbose context writes json and the recorder receives the plain message", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextVerbose())

		logging.LogWarnByCtxf(ctx, "value: %d", 1)
		logging.LogChangedByCtx(ctx, "changed")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 2)
		require.Equal(t, "warn", entries[0]["level"])
		require.Equal(t, "value: 1", entries[0]["msg"])
		require.Equal(t, "changed", entries[1]["event"])

		require.Equal(t, "value: 1\nchanged\n", logRecorder.String())
	})

	t.Run("message with percent and no arguments is unchanged", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		ctx := contextutils.ContextVerbose()

		logging.LogInfoByCtxf(ctx, messageWithPercent)

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)
		require.Equal(t, messageWithPercent, entries[0]["msg"])
	})

	t.Run("silent context writes nothing", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		ctx, logRecorder := logging.WithLogRecorder(contextutils.ContextSilent())

		logging.LogInfoByCtx(ctx, "a")
		logging.LogWarnByCtx(ctx, "a")
		logging.LogErrorByCtx(ctx, "a")
		logging.LogGoodByCtx(ctx, "a")
		logging.LogChangedByCtx(ctx, "a")

		require.Equal(t, "", buffer.String())
		require.Equal(t, "", logRecorder.String())
	})
}

func Test_JsonLogging_LinePrefix(t *testing.T) {
	t.Run("prefix is a separate field and the message is unchanged", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)

		logging.LogInfoWithLinePrefix("m", "p")

		entries := parseJsonLines(t, buffer)
		require.Len(t, entries, 1)
		require.Equal(t, "m", entries[0]["msg"])
		require.Equal(t, "p", entries[0]["prefix"])
		require.Equal(t, "info", entries[0]["level"])
	})
}

func Test_JsonLogging_OverrideTakesPrecedence(t *testing.T) {
	t.Run("override of Log is called instead of the json output", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)
		emitted := captureLog(t)

		logging.LogInfo("x")

		require.Equal(t, []string{"x"}, *emitted)
		require.Equal(t, "", buffer.String())
	})

	t.Run("override of a level function is called instead of the json output", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)

		var gotMessage string
		logging.OverrideLogWarn(func(logmessage string) {
			gotMessage = logmessage
		})
		defer logging.OverrideLogWarn(nil)

		logging.LogWarn("w")

		require.Equal(t, "w", gotMessage)
		require.Equal(t, "", buffer.String())
	})
}

func Test_JsonLogging_Concurrent(t *testing.T) {
	t.Run("only complete valid lines are written", func(t *testing.T) {
		buffer := enableJsonLoggingToBuffer(t)

		var wg sync.WaitGroup
		for range 20 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				logging.LogInfo("x")
			}()
		}
		wg.Wait()

		require.Len(t, parseJsonLines(t, buffer), 20)
	})
}
