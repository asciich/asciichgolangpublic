package synologynasutils_test

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
)

func TestApiErrorMessages(t *testing.T) {
	testCases := []struct {
		name             string
		response         string
		expectedCode     string
		expectedFragment string
	}{
		{
			name:             "no permission for the API",
			response:         `{"success":false,"error":{"code":105}}`,
			expectedCode:     "105",
			expectedFragment: "administrator",
		},
		{
			name:             "invalid session",
			response:         `{"success":false,"error":{"code":119}}`,
			expectedCode:     "119",
			expectedFragment: "Invalid session",
		},
		{
			name:             "unknown code",
			response:         `{"success":false,"error":{"code":999}}`,
			expectedCode:     "999",
			expectedFragment: "Unknown error code",
		},
		{
			name:             "missing code",
			response:         `{"success":false}`,
			expectedCode:     "-1",
			expectedFragment: "did not report an error code",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			var loggedOut atomic.Bool
			server := newFakeNasWithUpdateResponse(&loggedOut, testCase.response)
			defer server.Close()

			setEnv(t, testUsername, testPassword, server.URL, "")

			_, err := synologynasutils.IsUpdateAvailable(context.Background(), nil)
			require.Error(t, err)
			require.Contains(t, err.Error(), testCase.expectedCode, "the error must contain the numeric code")
			require.Contains(t, err.Error(), testCase.expectedFragment, "the error must contain a readable description")
		})
	}
}
