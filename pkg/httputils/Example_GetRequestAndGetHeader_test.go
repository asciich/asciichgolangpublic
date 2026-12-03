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

// Simple example how to read the headers of a response.
func Test_Example_GetRequestAndGetHeader(t *testing.T) {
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

	response, err := httputils.SendRequest(
		ctx,
		&httpoptions.RequestOptions{
			Url: "http://localhost:9123/hello_world.txt",
		},
	)
	require.NoError(t, err)

	// Get the value of a header, e.g. "text/plain; charset=utf-8":
	contentType, err := response.GetHeader("Content-Type")
	require.NoError(t, err)
	require.NotEmpty(t, contentType)

	// The header name is case-insensitive:
	contentTypeLowerCase, err := response.GetHeader("content-type")
	require.NoError(t, err)
	require.EqualValues(t, contentType, contentTypeLowerCase)

	// Use HasHeader to check for optional headers:
	hasHeader, err := response.HasHeader("X-Does-Not-Exist")
	require.NoError(t, err)
	require.False(t, hasHeader)

	// GetHeader returns an error if the header is missing.
	// This error can be identified as follows:
	_, err = response.GetHeader("X-Does-Not-Exist")
	require.Error(t, err)
	require.True(t, httpgeneric.IsErrorHeaderNotFound(err))
}
