package rfc3164utils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/loggeneric"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/rfc3164utils"
)

func TestParse(t *testing.T) {
	t.Run("line with tag", func(t *testing.T) {
		line := `<14>Dec 25 23:20:01 ds-muehlacker Connection: User [admin] from [192.168.1.20] logged in via [SSH].`

		parsed, err := rfc3164utils.Parse(line)
		require.NoError(t, err)

		require.Equal(t, loggeneric.FormatRfc3164, parsed.Format)
		require.Equal(t, "Dec 25 23:20:01", parsed.DeviceTimestamp)
		require.Equal(t, "ds-muehlacker", parsed.Hostname)
		require.Equal(t, "Connection", parsed.AppName)
		require.Equal(t, "", parsed.ProcId)
		require.Equal(t, "User [admin] from [192.168.1.20] logged in via [SSH].", parsed.Message)
		require.Equal(t, line, parsed.Raw)
		require.Equal(t, 1, *parsed.Facility)
		require.Equal(t, 6, *parsed.Severity)
	})

	t.Run("single digit day is padded with a space and tag with pid", func(t *testing.T) {
		parsed, err := rfc3164utils.Parse(`<13>Dec  5 03:04:05 host sshd[1234]: Accepted password for admin`)
		require.NoError(t, err)

		require.Equal(t, "Dec  5 03:04:05", parsed.DeviceTimestamp)
		require.Equal(t, "sshd", parsed.AppName)
		require.Equal(t, "1234", parsed.ProcId)
		require.Equal(t, "Accepted password for admin", parsed.Message)
	})

	t.Run("line without tag", func(t *testing.T) {
		parsed, err := rfc3164utils.Parse(`<14>Dec 25 23:20:01 host something happened here`)
		require.NoError(t, err)

		require.Equal(t, "", parsed.AppName)
		require.Equal(t, "something happened here", parsed.Message)
	})

	t.Run("RFC5424 line is not RFC3164", func(t *testing.T) {
		_, err := rfc3164utils.Parse(`<14>1 2026-12-25T23:20:01+01:00 host app 1 - - msg`)
		require.ErrorIs(t, err, rfc3164utils.ErrNotRfc3164)
	})

	t.Run("plain text is not RFC3164", func(t *testing.T) {
		_, err := rfc3164utils.Parse(`hello world`)
		require.ErrorIs(t, err, rfc3164utils.ErrNotRfc3164)
	})

	t.Run("empty line is an error", func(t *testing.T) {
		_, err := rfc3164utils.Parse("")
		require.Error(t, err)
	})
}
