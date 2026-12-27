package synologynasutils_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func TestGetModelName(t *testing.T) {
	t.Run("returns the model name for a non-admin account", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		model, err := synologynasutils.GetModelName(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testModel, model)
	})

	t.Run("logs out after reading", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetModelName(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, loggedOut.Load())
	})

	t.Run("missing model is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"serial":"X","uptime":1}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetModelName(context.Background(), nil)
		require.Error(t, err)
		require.True(t, loggedOut.Load(), "the session must be closed also on errors")
	})

	t.Run("missing password", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, "", server.URL, "")

		_, err := synologynasutils.GetModelName(context.Background(), nil)
		require.Error(t, err)
	})
}

func TestGetSerialNumber(t *testing.T) {
	t.Run("returns the serial number for a non-admin account", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		serial, err := synologynasutils.GetSerialNumber(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testSerial, serial)
	})

	t.Run("logs out after reading", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetSerialNumber(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, loggedOut.Load())
	})

	t.Run("missing serial number is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"model":"DS920+","uptime":1}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetSerialNumber(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("missing password", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, "", server.URL, "")

		_, err := synologynasutils.GetSerialNumber(context.Background(), nil)
		require.Error(t, err)
	})
}

func TestGetUptimeSeconds(t *testing.T) {
	t.Run("returns the uptime in seconds for a non-admin account", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		uptime, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testUptimeSeconds, uptime)
	})

	t.Run("logs out after reading", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, loggedOut.Load())
	})

	t.Run("uptime of zero is valid", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"model":"DS920+","serial":"X","uptime":0}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		uptime, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, 0, uptime)
	})

	t.Run("uptime as string is accepted", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"model":"DS920+","serial":"X","uptime":"120"}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		uptime, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, 120, uptime)
	})

	t.Run("missing uptime is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"model":"DS920+","serial":"X"}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.Error(t, err)
		require.True(t, loggedOut.Load(), "the session must be closed also on errors")
	})

	t.Run("negative uptime is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"model":"DS920+","serial":"X","uptime":-5}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("fractional uptime is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"model":"DS920+","serial":"X","uptime":1.5}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("non-numeric uptime is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, `{"success":true,"data":{"model":"DS920+","serial":"X","uptime":"abc"}}`, "")
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("missing password", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, "", server.URL, "")

		_, err := synologynasutils.GetUptimeSeconds(context.Background(), nil)
		require.Error(t, err)
	})
}

func TestGetServerName(t *testing.T) {
	t.Run("returns the server name", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		name, err := synologynasutils.GetServerName(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testServerName, name)
	})

	t.Run("logs out after reading", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetServerName(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, loggedOut.Load())
	})

	t.Run("empty server name is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, "", `{"success":true,"data":{"server_name":""}}`)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetServerName(context.Background(), nil)
		require.Error(t, err)
		require.True(t, loggedOut.Load(), "the session must be closed also on errors")
	})

	t.Run("missing server name is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, "", `{"success":true,"data":{"dns_primary":"192.168.0.1"}}`)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetServerName(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("permission denied is an error with a readable description", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithResponses(&loggedOut, "", `{"success":false,"error":{"code":105}}`)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetServerName(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "105")
		require.Contains(t, err.Error(), "administrator")
		require.True(t, loggedOut.Load())
	})

	t.Run("missing password", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, "", server.URL, "")

		_, err := synologynasutils.GetServerName(context.Background(), nil)
		require.Error(t, err)
	})
}
