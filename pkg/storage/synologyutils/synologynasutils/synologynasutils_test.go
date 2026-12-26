package synologynasutils_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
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
	testVersion  = "DSM 7.2.1-69057 Update 5"

	// The only session type the fake NAS accepts. Like a real NAS does for accounts which are not administrators.
	testSession = "FileStation"
)

// Returns the handler of a fake DSM Web API serving only the endpoints needed to read the version.
func newFakeNasHandler(loggedOut *atomic.Bool) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/webapi/auth.cgi", func(w http.ResponseWriter, r *http.Request) {
		err := r.ParseForm()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		switch r.PostForm.Get("method") {
		case "login":
			if r.PostForm.Get("account") != testUsername || r.PostForm.Get("passwd") != testPassword {
				fmt.Fprint(w, `{"success":false,"error":{"code":400}}`)
				return
			}

			// Permission denied for every session type except the one allowed for non-admin accounts (e.g. 'Core').
			if r.PostForm.Get("session") != testSession {
				fmt.Fprint(w, `{"success":false,"error":{"code":402}}`)
				return
			}

			fmt.Fprintf(w, `{"success":true,"data":{"sid":"%s"}}`, testSid)
		case "logout":
			if r.PostForm.Get("_sid") == testSid && r.PostForm.Get("session") == testSession {
				loggedOut.Store(true)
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

		if r.PostForm.Get("api") != "SYNO.DSM.Info" || r.PostForm.Get("method") != "getinfo" {
			http.Error(w, "unknown api", http.StatusBadRequest)
			return
		}

		fmt.Fprintf(w, `{"success":true,"data":{"model":"DS920+","version":"69057","version_string":"%s"}}`, testVersion)
	})

	return mux
}

// Starts a fake NAS using plain HTTP.
func newFakeNas(loggedOut *atomic.Bool) *httptest.Server {
	return httptest.NewServer(newFakeNasHandler(loggedOut))
}

// Starts a fake NAS using HTTPS with a certificate which is not trusted by the client.
func newFakeTlsNas(loggedOut *atomic.Bool) *httptest.Server {
	return httptest.NewTLSServer(newFakeNasHandler(loggedOut))
}

// Sets all environment variables. Always setting the insecure variable keeps the tests independent of the environment they run in.
func setEnv(t *testing.T, username string, password string, host string, insecure string) {
	t.Setenv("SYNOLOGY_NAS_USERNAME", username)
	t.Setenv("SYNOLOGY_NAS_PASSWORD", password)
	t.Setenv("SYNOLOGY_NAS_HOST", host)
	t.Setenv("SYNOLOGY_NAS_INSECURE", insecure)
}

func TestGetVersionAsString(t *testing.T) {
	t.Run("returns the version using the session type allowed for non-admin accounts", func(t *testing.T) {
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
