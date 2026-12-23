package httputils_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httputilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/testutils"
)

// Starts a web server on a random loopback port answering /status/<code> with the given status code.
func newStatusCodeTestServer() *httptest.Server {
	mux := http.NewServeMux()

	mux.HandleFunc("/status/", func(w http.ResponseWriter, r *http.Request) {
		code, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/status/"))
		if err != nil {
			http.Error(w, "invalid status code", http.StatusBadRequest)
			return
		}

		w.WriteHeader(code)
	})

	return httptest.NewServer(mux)
}

func Test_Client_GetStatusCode(t *testing.T) {
	implementations := []string{"nativeClient", "commandExecutorExec", "commandExecutorBash"}

	// Status codes accepted by the clients:
	acceptedStatusCodes := []int{200, 201}

	// Status codes the clients return together with ErrUnexpectedStatusCode:
	unexpectedStatusCodes := []int{401, 403, 404}

	for _, implementationName := range implementations {
		for _, statusCode := range acceptedStatusCodes {
			tt := struct {
				implementationName string
				statusCode         int
			}{implementationName, statusCode}

			t.Run(
				testutils.MustFormatAsTestname(tt),
				func(t *testing.T) {
					ctx := getCtx()

					server := newStatusCodeTestServer()
					defer server.Close()

					var client httputilsinterfaces.Client = getClientByImplementationName(t, tt.implementationName)
					response, err := client.SendRequest(ctx, &httpoptions.RequestOptions{Url: server.URL + "/status/" + strconv.Itoa(tt.statusCode)})
					require.NoError(t, err)

					statusCode, err := response.GetStatusCode()
					require.NoError(t, err)
					require.EqualValues(t, tt.statusCode, statusCode)
				},
			)
		}

		for _, statusCode := range unexpectedStatusCodes {
			tt := struct {
				implementationName string
				statusCode         int
			}{implementationName, statusCode}

			t.Run(
				testutils.MustFormatAsTestname(tt),
				func(t *testing.T) {
					ctx := getCtx()

					server := newStatusCodeTestServer()
					defer server.Close()

					var client httputilsinterfaces.Client = getClientByImplementationName(t, tt.implementationName)
					response, err := client.SendRequest(ctx, &httpoptions.RequestOptions{Url: server.URL + "/status/" + strconv.Itoa(tt.statusCode)})
					require.Error(t, err)
					require.ErrorIs(t, err, httpgeneric.ErrUnexpectedStatusCode)

					// The status code is available even if it was not the expected one:
					require.NotNil(t, response)
					statusCode, err := response.GetStatusCode()
					require.NoError(t, err)
					require.EqualValues(t, tt.statusCode, statusCode)
				},
			)
		}
	}
}
