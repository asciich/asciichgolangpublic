package httputils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/testwebserver"
)

// Simple example how to read the status code of a response.
func Test_Example_GetRequestAndGetStatusCode(t *testing.T) {
	// Preparation start...

	// Enable verbose output
	ctx := contextutils.WithVerbose(context.TODO())

	// Initialize the test web server:
	const port int = 9123
	testServer, err := testwebserver.GetTestWebServer(port)
	require.NoError(t, err)
	defer testServer.Stop(ctx)
	err = testServer.StartInBackground(ctx)
	require.NoError(t, err)
	// ... preparation end.

	// A successful request:
	response, err := httputils.SendRequest(
		ctx,
		&httpoptions.RequestOptions{
			Url: "http://localhost:9123/hello_world.txt",
		},
	)
	require.NoError(t, err)

	// Get the status code of the response:
	statusCode, err := response.GetStatusCode()
	require.NoError(t, err)
	require.EqualValues(t, 200, statusCode)

	// A status code other than 200 or 201 is returned together with an error:
	response, err = httputils.SendRequest(
		ctx,
		&httpoptions.RequestOptions{
			// This URL does not exist:
			Url: "http://localhost:9123/this-page-does-not-exist.txt",
		},
	)
	require.Error(t, err)
	require.True(t, httpgeneric.IsErrorUnexpectedStatusCode(err))

	// Even though an error was returned the status code of the response can be read:
	require.NotNil(t, response)
	statusCode, err = response.GetStatusCode()
	require.NoError(t, err)
	require.EqualValues(t, 404, statusCode)
}
