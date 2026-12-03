package httputils_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httputilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/testutils"
)

type exampleJson struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

// Starts a web server on a random loopback port with endpoints returning custom headers and JSON.
func newHeaderAndJsonTestServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/headers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Docker-Content-Digest", "sha256:abc")
		w.Header().Add("Link", `<http://localhost:5000/next>; rel="next"`)
		w.Header().Add("X-Multi", "one")
		w.Header().Add("X-Multi", "two")
		w.Header().Set("X-Colon-Value", "a:b:c")
		_, _ = w.Write([]byte("body"))
	})

	mux.HandleFunc("/headers-and-404", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Error-Reason", "not-here")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte("nothing here"))
	})

	mux.HandleFunc("/echo-request-header", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(r.Header.Get("X-Test")))
	})

	mux.HandleFunc("/json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"ubuntu","tags":["24.04","26.04"]}`))
	})

	mux.HandleFunc("/not-json", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("<html>this is not json</html>"))
	})

	return httptest.NewServer(mux)
}

func Test_Client_GetHeader(t *testing.T) {
	tests := []struct {
		implementationName string
	}{
		{"nativeClient"},
		{"commandExecutorExec"},
		{"commandExecutorBash"},
	}

	for _, tt := range tests {
		t.Run(
			testutils.MustFormatAsTestname(tt),
			func(t *testing.T) {
				ctx := getCtx()

				server := newHeaderAndJsonTestServer()
				defer server.Close()

				var client httputilsinterfaces.Client = getClientByImplementationName(t, tt.implementationName)
				response, err := client.SendRequest(ctx, &httpoptions.RequestOptions{Url: server.URL + "/headers"})
				require.NoError(t, err)

				t.Run("existing header", func(t *testing.T) {
					value, err := response.GetHeader("Docker-Content-Digest")
					require.NoError(t, err)
					require.EqualValues(t, "sha256:abc", value)
				})

				t.Run("name is case-insensitive", func(t *testing.T) {
					value, err := response.GetHeader("docker-content-digest")
					require.NoError(t, err)
					require.EqualValues(t, "sha256:abc", value)
				})

				t.Run("value containing colons", func(t *testing.T) {
					value, err := response.GetHeader("X-Colon-Value")
					require.NoError(t, err)
					require.EqualValues(t, "a:b:c", value)

					link, err := response.GetHeader("Link")
					require.NoError(t, err)
					require.EqualValues(t, `<http://localhost:5000/next>; rel="next"`, link)
				})

				t.Run("first value of a header with multiple values", func(t *testing.T) {
					value, err := response.GetHeader("X-Multi")
					require.NoError(t, err)
					require.EqualValues(t, "one", value)
				})

				t.Run("headers set by the web server itself", func(t *testing.T) {
					has, err := response.HasHeader("Content-Type")
					require.NoError(t, err)
					require.True(t, has)

					has, err = response.HasHeader("Date")
					require.NoError(t, err)
					require.True(t, has)
				})

				t.Run("not existing header", func(t *testing.T) {
					_, err := response.GetHeader("X-Does-Not-Exist")
					require.Error(t, err)
					require.ErrorIs(t, err, httpgeneric.ErrHeaderNotFound)
					require.True(t, httpgeneric.IsErrorHeaderNotFound(err))

					has, err := response.HasHeader("X-Does-Not-Exist")
					require.NoError(t, err)
					require.False(t, has)
				})
			},
		)
	}
}

func Test_Client_GetHeader_UnexpectedStatusCode(t *testing.T) {
	tests := []struct {
		implementationName string
	}{
		{"nativeClient"},
		{"commandExecutorExec"},
		{"commandExecutorBash"},
	}

	for _, tt := range tests {
		t.Run(
			testutils.MustFormatAsTestname(tt),
			func(t *testing.T) {
				ctx := getCtx()

				server := newHeaderAndJsonTestServer()
				defer server.Close()

				var client httputilsinterfaces.Client = getClientByImplementationName(t, tt.implementationName)
				response, err := client.SendRequest(ctx, &httpoptions.RequestOptions{Url: server.URL + "/headers-and-404"})
				require.Error(t, err)
				require.ErrorIs(t, err, httpgeneric.ErrUnexpectedStatusCode)

				// The headers are available even if the status code is not the expected one:
				require.NotNil(t, response)
				value, err := response.GetHeader("X-Error-Reason")
				require.NoError(t, err)
				require.EqualValues(t, "not-here", value)
			},
		)
	}
}

func Test_Client_SendRequestHeader(t *testing.T) {
	tests := []struct {
		implementationName string
	}{
		{"nativeClient"},
		{"commandExecutorExec"},
		{"commandExecutorBash"},
	}

	for _, tt := range tests {
		t.Run(
			testutils.MustFormatAsTestname(tt),
			func(t *testing.T) {
				ctx := getCtx()

				server := newHeaderAndJsonTestServer()
				defer server.Close()

				var client httputilsinterfaces.Client = getClientByImplementationName(t, tt.implementationName)
				body, err := client.SendRequestAndGetBodyAsString(
					ctx,
					&httpoptions.RequestOptions{
						Url:    server.URL + "/echo-request-header",
						Header: map[string]string{"X-Test": "hello header"},
					},
				)
				require.NoError(t, err)
				require.EqualValues(t, "hello header", body)
			},
		)
	}
}

func Test_Client_UnmarshalBodyAsJson(t *testing.T) {
	tests := []struct {
		implementationName string
	}{
		{"nativeClient"},
		{"commandExecutorExec"},
		{"commandExecutorBash"},
	}

	for _, tt := range tests {
		t.Run(
			testutils.MustFormatAsTestname(tt),
			func(t *testing.T) {
				ctx := getCtx()

				server := newHeaderAndJsonTestServer()
				defer server.Close()

				var client httputilsinterfaces.Client = getClientByImplementationName(t, tt.implementationName)

				t.Run("SendRequestAndUnmarshalJsonBody", func(t *testing.T) {
					target := exampleJson{}
					err := client.SendRequestAndUnmarshalJsonBody(ctx, &httpoptions.RequestOptions{Url: server.URL + "/json"}, &target)
					require.NoError(t, err)
					require.EqualValues(t, "ubuntu", target.Name)
					require.EqualValues(t, []string{"24.04", "26.04"}, target.Tags)
				})

				t.Run("Response.UnmarshalBodyAsJson", func(t *testing.T) {
					response, err := client.SendRequest(ctx, &httpoptions.RequestOptions{Url: server.URL + "/json"})
					require.NoError(t, err)

					target := map[string]any{}
					err = response.UnmarshalBodyAsJson(&target)
					require.NoError(t, err)
					require.EqualValues(t, "ubuntu", target["name"])
				})

				t.Run("invalid JSON", func(t *testing.T) {
					target := exampleJson{}
					err := client.SendRequestAndUnmarshalJsonBody(ctx, &httpoptions.RequestOptions{Url: server.URL + "/not-json"}, &target)
					require.Error(t, err)
					require.Contains(t, err.Error(), "this is not json")
				})

				t.Run("unexpected status code", func(t *testing.T) {
					target := exampleJson{}
					err := client.SendRequestAndUnmarshalJsonBody(ctx, &httpoptions.RequestOptions{Url: server.URL + "/does-not-exist"}, &target)
					require.Error(t, err)
					require.ErrorIs(t, err, httpgeneric.ErrUnexpectedStatusCode)
					require.Empty(t, target.Name)
				})

				t.Run("nil target", func(t *testing.T) {
					err := client.SendRequestAndUnmarshalJsonBody(ctx, &httpoptions.RequestOptions{Url: server.URL + "/json"}, nil)
					require.Error(t, err)
				})

				t.Run("nil request options", func(t *testing.T) {
					target := exampleJson{}
					err := client.SendRequestAndUnmarshalJsonBody(ctx, nil, &target)
					require.Error(t, err)
				})
			},
		)
	}
}
