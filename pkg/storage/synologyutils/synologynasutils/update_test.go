package synologynasutils_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

const (
	testAvailableVersion = "DSM 7.2.2-72806"

	updateAvailableResponse            = `{"success":true,"data":{"update":{"available":true,"version":"DSM 7.2.2-72806"}}}`
	updateAvailableTopLevelResponse    = `{"success":true,"data":{"available":true,"version":"DSM 7.2.2-72806"}}`
	updateAvailableNoVersionResponse   = `{"success":true,"data":{"update":{"available":true}}}`
	noUpdateAvailableResponse          = `{"success":true,"data":{"update":{"available":false}}}`
	noUpdateAvailableTopLevelResponse  = `{"success":true,"data":{"available":false}}`
	permissionDeniedUpdateCheckRespone = `{"success":false,"error":{"code":105}}`
)

func TestIsUpdateAvailable(t *testing.T) {
	t.Run("update available", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, updateAvailableResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		available, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, available)
	})

	t.Run("update available without update wrapper", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, updateAvailableTopLevelResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		available, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, available)
	})

	t.Run("no update available", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, noUpdateAvailableResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		available, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.NoError(t, err)
		require.False(t, available)
	})

	t.Run("no update available without update wrapper", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, noUpdateAvailableTopLevelResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		available, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.NoError(t, err)
		require.False(t, available)
	})

	t.Run("logs out after the check", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, noUpdateAvailableResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, loggedOut.Load())
	})

	t.Run("permission denied is an error and the session is closed", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, permissionDeniedUpdateCheckRespone)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		available, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "105")
		require.False(t, available)
		require.True(t, loggedOut.Load())
	})

	t.Run("missing password", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, noUpdateAvailableResponse)
		defer server.Close()

		setEnv(t, testUsername, "", server.URL, "")

		_, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.Error(t, err)
	})
}

func TestGetAvailableVersionAsString(t *testing.T) {
	t.Run("update available", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, updateAvailableResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		version, err := synologynasutils.GetAvailableVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testAvailableVersion, version)
	})

	t.Run("update available without update wrapper", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, updateAvailableTopLevelResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		version, err := synologynasutils.GetAvailableVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testAvailableVersion, version)
	})

	t.Run("no update available returns an empty string and no error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, noUpdateAvailableResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		version, err := synologynasutils.GetAvailableVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, "", version)
	})

	t.Run("update available without version is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, updateAvailableNoVersionResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetAvailableVersionAsString(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("logs out after the check", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, updateAvailableResponse)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetAvailableVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, loggedOut.Load())
	})

	t.Run("permission denied is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNasWithUpdateResponse(&loggedOut, permissionDeniedUpdateCheckRespone)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetAvailableVersionAsString(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "105")
	})
}
