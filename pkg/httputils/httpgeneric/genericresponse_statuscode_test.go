package httpgeneric_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
)

func Test_GenericResponse_GetStatusCode(t *testing.T) {
	t.Run("status code set", func(t *testing.T) {
		response := httpgeneric.NewGenericResponse()
		require.NoError(t, response.SetStatusCode(404))

		statusCode, err := response.GetStatusCode()
		require.NoError(t, err)
		require.EqualValues(t, 404, statusCode)
	})

	t.Run("status code is replaced when set again", func(t *testing.T) {
		response := httpgeneric.NewGenericResponse()
		require.NoError(t, response.SetStatusCode(404))
		require.NoError(t, response.SetStatusCode(200))

		statusCode, err := response.GetStatusCode()
		require.NoError(t, err)
		require.EqualValues(t, 200, statusCode)
	})

	t.Run("status code never set", func(t *testing.T) {
		_, err := httpgeneric.NewGenericResponse().GetStatusCode()
		require.Error(t, err)
	})

	t.Run("invalid status code can not be set", func(t *testing.T) {
		response := httpgeneric.NewGenericResponse()

		require.Error(t, response.SetStatusCode(0))
		require.Error(t, response.SetStatusCode(-1))

		_, err := response.GetStatusCode()
		require.Error(t, err)
	})
}
