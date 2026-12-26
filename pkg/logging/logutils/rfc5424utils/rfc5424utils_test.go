package rfc5424utils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/loggeneric"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/rfc5424utils"
)

func TestParse(t *testing.T) {
	t.Run("simple line without structured data", func(t *testing.T) {
		line := `<14>1 2026-12-25T23:20:01+01:00 ds-muehlacker Connection 4321 - - User [admin] from [192.168.1.20] logged in via [SSH].`

		parsed, err := rfc5424utils.Parse(line)
		require.NoError(t, err)

		require.Equal(t, loggeneric.FormatRfc5424, parsed.Format)
		require.Equal(t, "2026-12-25T23:20:01+01:00", parsed.DeviceTimestamp)
		require.Equal(t, "ds-muehlacker", parsed.Hostname)
		require.Equal(t, "Connection", parsed.AppName)
		require.Equal(t, "4321", parsed.ProcId)
		require.Equal(t, "", parsed.MsgId)
		require.Nil(t, parsed.StructuredData)
		require.Equal(t, "User [admin] from [192.168.1.20] logged in via [SSH].", parsed.Message)
		require.Equal(t, line, parsed.Raw)

		require.Equal(t, 1, *parsed.Facility)
		require.Equal(t, 6, *parsed.Severity)
		require.Equal(t, loggeneric.LevelInfo, parsed.Level)
	})

	t.Run("structured data", func(t *testing.T) {
		line := `<165>1 2026-12-25T23:20:01.003+01:00 ds-muehlacker myapp 987 ID47 [exampleSDID@32473 iut="3" eventSource="App" eventID="1011"][meta user="John Doe"] Something happened`

		parsed, err := rfc5424utils.Parse(line)
		require.NoError(t, err)

		require.Equal(t, "ID47", parsed.MsgId)
		require.Equal(t, map[string]map[string]string{
			"exampleSDID@32473": {"iut": "3", "eventSource": "App", "eventID": "1011"},
			"meta":              {"user": "John Doe"},
		}, parsed.StructuredData)
		require.Equal(t, "Something happened", parsed.Message)
		require.Equal(t, 20, *parsed.Facility)
		require.Equal(t, 5, *parsed.Severity)
	})

	t.Run("escaped characters in structured data", func(t *testing.T) {
		parsed, err := rfc5424utils.Parse(`<14>1 - h a 1 m [x a="say \"hi\" \] \\"] msg`)
		require.NoError(t, err)

		require.Equal(t, `say "hi" ] \`, parsed.StructuredData["x"]["a"])
		require.Equal(t, "msg", parsed.Message)
	})

	t.Run("nil values are returned as empty strings", func(t *testing.T) {
		parsed, err := rfc5424utils.Parse(`<14>1 - - - - - - hi`)
		require.NoError(t, err)

		require.Equal(t, "", parsed.DeviceTimestamp)
		require.Equal(t, "", parsed.Hostname)
		require.Equal(t, "", parsed.AppName)
		require.Equal(t, "", parsed.ProcId)
		require.Equal(t, "", parsed.MsgId)
		require.Equal(t, "hi", parsed.Message)
	})

	t.Run("BOM is removed from message", func(t *testing.T) {
		parsed, err := rfc5424utils.Parse("<14>1 - h a 1 m - \ufeffHello")
		require.NoError(t, err)
		require.Equal(t, "Hello", parsed.Message)
	})

	t.Run("message is optional", func(t *testing.T) {
		parsed, err := rfc5424utils.Parse(`<14>1 - h a 1 m -`)
		require.NoError(t, err)
		require.Equal(t, "", parsed.Message)
	})

	t.Run("RFC3164 line is not RFC5424", func(t *testing.T) {
		_, err := rfc5424utils.Parse(`<14>Dec 25 23:20:01 host tag: msg`)
		require.ErrorIs(t, err, rfc5424utils.ErrNotRfc5424)
	})

	t.Run("invalid priority is not RFC5424", func(t *testing.T) {
		_, err := rfc5424utils.Parse(`<999>1 - h a 1 m - msg`)
		require.ErrorIs(t, err, rfc5424utils.ErrNotRfc5424)
	})

	t.Run("empty line is an error", func(t *testing.T) {
		_, err := rfc5424utils.Parse("")
		require.Error(t, err)
	})
}
