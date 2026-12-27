package synologynasutils_test

import (
	"context"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

// A fake NAS accepting only one session type and recording the login attempts.
type sessionFixture struct {
	server    *httptest.Server
	attempts  *loginAttempts
	loggedOut *atomic.Bool
}

// Starts a fake NAS which only accepts the given session type. It is stopped when the test is done.
func newSessionFixture(t *testing.T, allowedSession string) *sessionFixture {
	t.Helper()

	ret := &sessionFixture{
		attempts:  &loginAttempts{},
		loggedOut: &atomic.Bool{},
	}

	ret.server = newFakeNasWithConfig(&fakeNasConfig{
		allowedSession: allowedSession,
		loggedOut:      ret.loggedOut,
		attempts:       ret.attempts,
	})
	t.Cleanup(ret.server.Close)

	return ret
}

func TestGetVersionAsString_sessionTypes(t *testing.T) {
	const (
		core        = synologynasutilsoptions.SessionCore
		fileStation = synologynasutilsoptions.SessionFileStation
	)

	t.Run("administrator: Core is accepted at the first attempt", func(t *testing.T) {
		fixture := newSessionFixture(t, core)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")

		version, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
		require.EqualValues(t, []string{core}, fixture.attempts.get())
		require.True(t, fixture.loggedOut.Load(), "the logout must use the session type used to log in")
	})

	t.Run("non-admin: falls back to FileStation after Core is rejected", func(t *testing.T) {
		fixture := newSessionFixture(t, fileStation)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")

		version, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
		require.EqualValues(t, []string{core, fileStation}, fixture.attempts.get())
		require.True(t, fixture.loggedOut.Load(), "the logout must use the session type used to log in")
	})

	t.Run("update check works with the Core session of an administrator", func(t *testing.T) {
		fixture := newSessionFixture(t, core)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")

		available, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
		require.NoError(t, err)
		require.False(t, available)
		require.EqualValues(t, []string{core}, fixture.attempts.get())
		require.True(t, fixture.loggedOut.Load())
	})

	t.Run("wrong password stops after the first attempt", func(t *testing.T) {
		fixture := newSessionFixture(t, fileStation)
		setEnv(t, testUsername, "wrong-password", fixture.server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "400")
		require.Contains(t, err.Error(), "incorrect password")
		require.EqualValues(t, []string{core}, fixture.attempts.get())
	})

	t.Run("all session types rejected", func(t *testing.T) {
		fixture := newSessionFixture(t, "SomethingElse")
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), core)
		require.Contains(t, err.Error(), fileStation)
		require.Contains(t, err.Error(), "402")
		require.EqualValues(t, []string{core, fileStation}, fixture.attempts.get())
		require.False(t, fixture.loggedOut.Load())
	})
}

func TestGetVersionAsString_pinnedSession(t *testing.T) {
	const (
		core        = synologynasutilsoptions.SessionCore
		fileStation = synologynasutilsoptions.SessionFileStation
	)

	t.Run("option skips the detection", func(t *testing.T) {
		fixture := newSessionFixture(t, fileStation)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")

		version, err := synologynasutils.GetVersionAsString(context.Background(), &synologynasutilsoptions.ConnectionOptions{Session: fileStation})
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
		require.EqualValues(t, []string{fileStation}, fixture.attempts.get())
		require.True(t, fixture.loggedOut.Load())
	})

	t.Run("env var skips the detection", func(t *testing.T) {
		fixture := newSessionFixture(t, core)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")
		t.Setenv("SYNOLOGY_NAS_SESSION", core)

		version, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
		require.EqualValues(t, []string{core}, fixture.attempts.get())
	})

	t.Run("option has precedence over the env var", func(t *testing.T) {
		fixture := newSessionFixture(t, core)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")
		t.Setenv("SYNOLOGY_NAS_SESSION", fileStation)

		version, err := synologynasutils.GetVersionAsString(context.Background(), &synologynasutilsoptions.ConnectionOptions{Session: core})
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
		require.EqualValues(t, []string{core}, fixture.attempts.get())
	})

	t.Run("session type is case-insensitive", func(t *testing.T) {
		fixture := newSessionFixture(t, fileStation)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")
		t.Setenv("SYNOLOGY_NAS_SESSION", "filestation")

		version, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
		require.EqualValues(t, []string{fileStation}, fixture.attempts.get())
	})

	t.Run("a rejected pinned session type does not fall back", func(t *testing.T) {
		fixture := newSessionFixture(t, fileStation)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), &synologynasutilsoptions.ConnectionOptions{Session: core})
		require.Error(t, err)
		require.Contains(t, err.Error(), "402")
		require.EqualValues(t, []string{core}, fixture.attempts.get())
	})

	t.Run("invalid env var value is an error before any request", func(t *testing.T) {
		fixture := newSessionFixture(t, core)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")
		t.Setenv("SYNOLOGY_NAS_SESSION", "Foo")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "SYNOLOGY_NAS_SESSION")
		require.Contains(t, err.Error(), core)
		require.Empty(t, fixture.attempts.get())
	})

	t.Run("invalid option value is an error before any request", func(t *testing.T) {
		fixture := newSessionFixture(t, core)
		setEnv(t, testUsername, testPassword, fixture.server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), &synologynasutilsoptions.ConnectionOptions{Session: "Foo"})
		require.Error(t, err)
		require.Contains(t, err.Error(), "--session")
		require.Contains(t, err.Error(), fileStation)
		require.Empty(t, fixture.attempts.get())
	})
}
