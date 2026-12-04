package httputils_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
)

// Simple example how to request JSON data and unmarshal it into a struct.
func Test_Example_GetRequestAndUnmarshalJsonBody(t *testing.T) {
	// Preparation start...

	// Enable verbose output
	ctx := contextutils.WithVerbose(context.TODO())

	// A small web server returning JSON:
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"name":"ubuntu","tags":["24.04","26.04"]}`))
	}))
	defer server.Close()
	// ... preparation end.

	// The structure the JSON data is unmarshaled into:
	type image struct {
		Name string   `json:"name"`
		Tags []string `json:"tags"`
	}

	// Send the request and unmarshal the JSON body into the pointer given as last argument:
	target := image{}
	err := httputils.SendRequestAndUnmarshalJsonBody(
		ctx,
		&httpoptions.RequestOptions{
			Url: server.URL,
		},
		&target,
	)
	require.NoError(t, err)

	require.EqualValues(t, "ubuntu", target.Name)
	require.EqualValues(t, []string{"24.04", "26.04"}, target.Tags)

	// An error is returned if the status code is unexpected (e.g. 404) or the body is not valid JSON.
}
