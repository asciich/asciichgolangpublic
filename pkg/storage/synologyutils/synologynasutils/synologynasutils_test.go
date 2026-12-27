package synologynasutils_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

const (
	testUsername = "testuser"
	testPassword = "testpassword"
	testSid      = "test-session-id"

	// The values reported by the fake NAS.
	testVersion       = "DSM 7.2.1-69057 Update 5"
	testModel         = "DS920+"
	testSerial        = "TESTSERIAL123"
	testUptimeSeconds = 3299114 // Must match the uptime in defaultInfoResponse.
	testServerName    = "test-nas"

	// The session type the fake NAS accepts by default. Like a real NAS does for accounts which are not administrators.
	testSession = synologynasutilsoptions.SessionFileStation

	// The response of the update check of the fake NAS if nothing else is requested.
	defaultUpdateResponse = `{"success":true,"data":{"update":{"available":false}}}`

	// The response of the DSM info (SYNO.DSM.Info getinfo) of the fake NAS if nothing else is requested.
	defaultInfoResponse = `{"success":true,"data":{"model":"` + testModel + `","serial":"` + testSerial + `","uptime":3299114,"version":"69057","version_string":"` + testVersion + `"}}`

	// The response of the network settings (SYNO.Core.Network get) of the fake NAS if nothing else is requested.
	defaultNetworkResponse = `{"success":true,"data":{"server_name":"` + testServerName + `","dns_primary":"192.168.0.1"}}`
)

// Records the session types of all login attempts of a fake NAS.
type loginAttempts struct {
	mutex    sync.Mutex
	sessions []string
}

func (l *loginAttempts) add(session string) {
	if l == nil {
		return
	}

	l.mutex.Lock()
	defer l.mutex.Unlock()

	l.sessions = append(l.sessions, session)
}

// Returns a copy of the session types of all login attempts in the order they happened.
func (l *loginAttempts) get() []string {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	ret := []string{}
	ret = append(ret, l.sessions...)

	return ret
}

// Configuration of a fake NAS.
type fakeNasConfig struct {
	// The only session type accepted for logins. Every other one is rejected with the error code 402.
	allowedSession string

	// The response to every update check. If empty defaultUpdateResponse is used.
	updateResponse string

	// The response to every DSM info request. If empty defaultInfoResponse is used.
	infoResponse string

	// The response to every network settings request. If empty defaultNetworkResponse is used.
	networkResponse string

	// Is set to true if a logout with the allowed session type and the right session id happened.
	loggedOut *atomic.Bool

	// Optional. Records the session types of all login attempts.
	attempts *loginAttempts
}

// Returns the handler of a fake DSM Web API serving only the endpoints needed by the tests.
func newFakeNasHandler(config *fakeNasConfig) http.Handler {
	updateResponse := config.updateResponse
	if updateResponse == "" {
		updateResponse = defaultUpdateResponse
	}

	infoResponse := config.infoResponse
	if infoResponse == "" {
		infoResponse = defaultInfoResponse
	}

	networkResponse := config.networkResponse
	if networkResponse == "" {
		networkResponse = defaultNetworkResponse
	}

	mux := http.NewServeMux()

	mux.HandleFunc("/webapi/auth.cgi", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		switch r.PostForm.Get("method") {
		case "login":
			config.attempts.add(r.PostForm.Get("session"))

			if r.PostForm.Get("account") != testUsername || r.PostForm.Get("passwd") != testPassword {
				fmt.Fprint(w, `{"success":false,"error":{"code":400}}`)
				return
			}

			// Permission denied for every session type except the allowed one.
			if r.PostForm.Get("session") != config.allowedSession {
				fmt.Fprint(w, `{"success":false,"error":{"code":402}}`)
				return
			}

			fmt.Fprintf(w, `{"success":true,"data":{"sid":"%s"}}`, testSid)
		case "logout":
			if r.PostForm.Get("_sid") == testSid && r.PostForm.Get("session") == config.allowedSession {
				config.loggedOut.Store(true)
			}

			fmt.Fprint(w, `{"success":true}`)
		default:
			http.Error(w, "unknown method", http.StatusBadRequest)
		}
	})

	mux.HandleFunc("/webapi/entry.cgi", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		if r.PostForm.Get("_sid") != testSid {
			fmt.Fprint(w, `{"success":false,"error":{"code":119}}`)
			return
		}

		api := r.PostForm.Get("api")
		method := r.PostForm.Get("method")

		switch {
		case api == "SYNO.DSM.Info" && method == "getinfo":
			fmt.Fprint(w, infoResponse)
		case api == "SYNO.Core.Network" && method == "get":
			fmt.Fprint(w, networkResponse)
		case api == "SYNO.Core.Upgrade.Server" && method == "check":
			fmt.Fprint(w, updateResponse)
		default:
			http.Error(w, "unknown api", http.StatusBadRequest)
		}
	})

	return mux
}

// Starts a fake NAS using plain HTTP with the given configuration.
func newFakeNasWithConfig(config *fakeNasConfig) *httptest.Server {
	return httptest.NewServer(newFakeNasHandler(config))
}

// Starts a fake NAS using plain HTTP which only accepts the session type of non-admin accounts. No update is available.
func newFakeNas(loggedOut *atomic.Bool) *httptest.Server {
	return newFakeNasWithUpdateResponse(loggedOut, defaultUpdateResponse)
}

// Starts a fake NAS using plain HTTP which only accepts the session type of non-admin accounts
// and answers every update check with the given response.
func newFakeNasWithUpdateResponse(loggedOut *atomic.Bool, updateResponse string) *httptest.Server {
	return newFakeNasWithConfig(&fakeNasConfig{
		allowedSession: testSession,
		updateResponse: updateResponse,
		loggedOut:      loggedOut,
	})
}

// Starts a fake NAS using plain HTTP which only accepts the session type of non-admin accounts
// and answers every DSM info and network settings request with the given responses.
// An empty response means the default response.
func newFakeNasWithResponses(loggedOut *atomic.Bool, infoResponse string, networkResponse string) *httptest.Server {
	return newFakeNasWithConfig(&fakeNasConfig{
		allowedSession:  testSession,
		infoResponse:    infoResponse,
		networkResponse: networkResponse,
		loggedOut:       loggedOut,
	})
}

// Starts a fake NAS using HTTPS with a certificate which is not trusted by the client.
func newFakeTlsNas(loggedOut *atomic.Bool) *httptest.Server {
	return httptest.NewTLSServer(newFakeNasHandler(&fakeNasConfig{
		allowedSession: testSession,
		loggedOut:      loggedOut,
	}))
}

// Sets all environment variables. Always setting the optional ones keeps the tests independent of the environment they run in.
func setEnv(t *testing.T, username string, password string, host string, insecure string) {
	t.Setenv("SYNOLOGY_NAS_USERNAME", username)
	t.Setenv("SYNOLOGY_NAS_PASSWORD", password)
	t.Setenv("SYNOLOGY_NAS_HOST", host)
	t.Setenv("SYNOLOGY_NAS_INSECURE", insecure)
	t.Setenv("SYNOLOGY_NAS_SESSION", "")
}

func TestGetVersionAsString(t *testing.T) {
	t.Run("returns the version for a non-admin account (falls back to the FileStation session)", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		version, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
	})

	t.Run("logs out after reading the version", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.True(t, loggedOut.Load())
	})

	t.Run("missing username", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, "", testPassword, server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("missing password", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, "", server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("wrong password", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, "wrong-password", server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
		require.NotContains(t, err.Error(), "wrong-password")
	})
}

func TestGetVersionAsString_insecure(t *testing.T) {
	t.Run("untrusted certificate fails by default", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeTlsNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "SYNOLOGY_NAS_INSECURE", "the error must hint how to skip the verification")
	})

	t.Run("untrusted certificate fails with Insecure false", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeTlsNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		_, err := synologynasutils.GetVersionAsString(context.Background(), &synologynasutilsoptions.ConnectionOptions{Insecure: false})
		require.Error(t, err)
	})

	t.Run("untrusted certificate works with Insecure option", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeTlsNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "")

		version, err := synologynasutils.GetVersionAsString(context.Background(), &synologynasutilsoptions.ConnectionOptions{Insecure: true})
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
		require.True(t, loggedOut.Load())
	})

	t.Run("untrusted certificate works with env var true", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeTlsNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "true")

		version, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
	})

	t.Run("untrusted certificate fails with env var false", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeTlsNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "false")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
	})

	t.Run("invalid env var value is an error", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeTlsNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "maybe")

		_, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), "SYNOLOGY_NAS_INSECURE")
	})

	t.Run("insecure also works with plain HTTP", func(t *testing.T) {
		var loggedOut atomic.Bool
		server := newFakeNas(&loggedOut)
		defer server.Close()

		setEnv(t, testUsername, testPassword, server.URL, "true")

		version, err := synologynasutils.GetVersionAsString(context.Background(), nil)
		require.NoError(t, err)
		require.EqualValues(t, testVersion, version)
	})
}
