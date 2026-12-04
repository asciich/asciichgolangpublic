package httpgeneric_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
)

func newResponseWithHeaders(t *testing.T) *httpgeneric.GenericResponse {
	t.Helper()

	response := httpgeneric.NewGenericResponse()

	err := response.SetHeaders(http.Header{
		"Docker-Content-Digest": {"sha256:abc"},
		"Link":                  {`<https://example.com/next>; rel="next"`, `<https://example.com/prev>; rel="prev"`},
		"X-Empty":               {""},
	})
	require.NoError(t, err)

	return response
}

func Test_GenericResponse_GetHeader(t *testing.T) {
	t.Run("existing header", func(t *testing.T) {
		value, err := newResponseWithHeaders(t).GetHeader("Docker-Content-Digest")
		require.NoError(t, err)
		require.EqualValues(t, "sha256:abc", value)
	})

	t.Run("name is case-insensitive", func(t *testing.T) {
		response := newResponseWithHeaders(t)

		for _, name := range []string{"docker-content-digest", "DOCKER-CONTENT-DIGEST", "Docker-content-Digest"} {
			value, err := response.GetHeader(name)
			require.NoError(t, err)
			require.EqualValues(t, "sha256:abc", value)
		}
	})

	t.Run("returns the first value of a header with multiple values", func(t *testing.T) {
		value, err := newResponseWithHeaders(t).GetHeader("Link")
		require.NoError(t, err)
		require.EqualValues(t, `<https://example.com/next>; rel="next"`, value)
	})

	t.Run("header with empty value exists", func(t *testing.T) {
		value, err := newResponseWithHeaders(t).GetHeader("X-Empty")
		require.NoError(t, err)
		require.EqualValues(t, "", value)
	})

	t.Run("not existing header returns ErrHeaderNotFound", func(t *testing.T) {
		_, err := newResponseWithHeaders(t).GetHeader("X-Does-Not-Exist")
		require.Error(t, err)
		require.ErrorIs(t, err, httpgeneric.ErrHeaderNotFound)
		require.True(t, httpgeneric.IsErrorHeaderNotFound(err))
	})

	t.Run("headers never set returns ErrHeaderNotFound", func(t *testing.T) {
		_, err := httpgeneric.NewGenericResponse().GetHeader("Docker-Content-Digest")
		require.Error(t, err)
		require.ErrorIs(t, err, httpgeneric.ErrHeaderNotFound)
	})

	t.Run("empty name", func(t *testing.T) {
		_, err := newResponseWithHeaders(t).GetHeader("")
		require.Error(t, err)
		require.False(t, httpgeneric.IsErrorHeaderNotFound(err))
	})
}

func Test_GenericResponse_HasHeader(t *testing.T) {
	t.Run("existing header", func(t *testing.T) {
		has, err := newResponseWithHeaders(t).HasHeader("Docker-Content-Digest")
		require.NoError(t, err)
		require.True(t, has)
	})

	t.Run("name is case-insensitive", func(t *testing.T) {
		has, err := newResponseWithHeaders(t).HasHeader("docker-content-digest")
		require.NoError(t, err)
		require.True(t, has)
	})

	t.Run("header with empty value exists", func(t *testing.T) {
		has, err := newResponseWithHeaders(t).HasHeader("X-Empty")
		require.NoError(t, err)
		require.True(t, has)
	})

	t.Run("not existing header", func(t *testing.T) {
		has, err := newResponseWithHeaders(t).HasHeader("X-Does-Not-Exist")
		require.NoError(t, err)
		require.False(t, has)
	})

	t.Run("headers never set", func(t *testing.T) {
		has, err := httpgeneric.NewGenericResponse().HasHeader("Docker-Content-Digest")
		require.NoError(t, err)
		require.False(t, has)
	})

	t.Run("empty name", func(t *testing.T) {
		_, err := newResponseWithHeaders(t).HasHeader("")
		require.Error(t, err)
	})
}

func Test_GenericResponse_SetHeaders(t *testing.T) {
	t.Run("nil headers", func(t *testing.T) {
		err := httpgeneric.NewGenericResponse().SetHeaders(nil)
		require.Error(t, err)
	})

	t.Run("empty headers", func(t *testing.T) {
		response := httpgeneric.NewGenericResponse()

		err := response.SetHeaders(http.Header{})
		require.NoError(t, err)

		has, err := response.HasHeader("Link")
		require.NoError(t, err)
		require.False(t, has)
	})

	t.Run("not canonical header names are found", func(t *testing.T) {
		response := httpgeneric.NewGenericResponse()

		// A map literal does not canonicalize the keys.
		err := response.SetHeaders(http.Header{"docker-content-digest": {"sha256:abc"}})
		require.NoError(t, err)

		value, err := response.GetHeader("Docker-Content-Digest")
		require.NoError(t, err)
		require.EqualValues(t, "sha256:abc", value)
	})

	t.Run("headers are copied", func(t *testing.T) {
		headers := http.Header{"Docker-Content-Digest": {"sha256:abc"}}

		response := httpgeneric.NewGenericResponse()
		err := response.SetHeaders(headers)
		require.NoError(t, err)

		// Changing the original must not change the response:
		headers.Set("Docker-Content-Digest", "sha256:changed")
		headers["Docker-Content-Digest"][0] = "sha256:changed-in-place"
		headers.Set("X-Added-Later", "value")

		value, err := response.GetHeader("Docker-Content-Digest")
		require.NoError(t, err)
		require.EqualValues(t, "sha256:abc", value)

		has, err := response.HasHeader("X-Added-Later")
		require.NoError(t, err)
		require.False(t, has)
	})

	t.Run("setting again replaces the headers", func(t *testing.T) {
		response := newResponseWithHeaders(t)

		err := response.SetHeaders(http.Header{"X-New": {"1"}})
		require.NoError(t, err)

		has, err := response.HasHeader("Docker-Content-Digest")
		require.NoError(t, err)
		require.False(t, has)

		value, err := response.GetHeader("X-New")
		require.NoError(t, err)
		require.EqualValues(t, "1", value)
	})
}

func Test_GenericResponse_UnmarshalBodyAsJson(t *testing.T) {
	type example struct {
		Name string   `json:"name"`
		Tags []string `json:"tags"`
	}

	newResponseWithBody := func(t *testing.T, body string) *httpgeneric.GenericResponse {
		t.Helper()

		response := httpgeneric.NewGenericResponse()
		require.NoError(t, response.SetBody([]byte(body)))

		return response
	}

	t.Run("struct", func(t *testing.T) {
		response := newResponseWithBody(t, `{"name":"ubuntu","tags":["24.04","26.04"]}`)

		target := example{}
		err := response.UnmarshalBodyAsJson(&target)
		require.NoError(t, err)
		require.EqualValues(t, "ubuntu", target.Name)
		require.EqualValues(t, []string{"24.04", "26.04"}, target.Tags)
	})

	t.Run("map", func(t *testing.T) {
		response := newResponseWithBody(t, `{"hello":"world"}`)

		target := map[string]string{}
		err := response.UnmarshalBodyAsJson(&target)
		require.NoError(t, err)
		require.EqualValues(t, map[string]string{"hello": "world"}, target)
	})

	t.Run("unknown fields are ignored", func(t *testing.T) {
		response := newResponseWithBody(t, `{"name":"ubuntu","unknown":42}`)

		target := example{}
		err := response.UnmarshalBodyAsJson(&target)
		require.NoError(t, err)
		require.EqualValues(t, "ubuntu", target.Name)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		response := newResponseWithBody(t, `<html>not json</html>`)

		target := example{}
		err := response.UnmarshalBodyAsJson(&target)
		require.Error(t, err)
		require.Contains(t, err.Error(), "not json")
	})

	t.Run("empty body", func(t *testing.T) {
		response := newResponseWithBody(t, "")

		target := example{}
		err := response.UnmarshalBodyAsJson(&target)
		require.Error(t, err)
	})

	t.Run("long invalid body is truncated in the error", func(t *testing.T) {
		longBody := make([]byte, 5000)
		for i := range longBody {
			longBody[i] = 'x'
		}

		response := httpgeneric.NewGenericResponse()
		require.NoError(t, response.SetBody(longBody))

		target := example{}
		err := response.UnmarshalBodyAsJson(&target)
		require.Error(t, err)
		require.Less(t, len(err.Error()), 2000)
	})

	t.Run("body not set", func(t *testing.T) {
		target := example{}
		err := httpgeneric.NewGenericResponse().UnmarshalBodyAsJson(&target)
		require.Error(t, err)
	})

	t.Run("nil target", func(t *testing.T) {
		response := newResponseWithBody(t, `{}`)

		err := response.UnmarshalBodyAsJson(nil)
		require.Error(t, err)
	})

	t.Run("target is not a pointer", func(t *testing.T) {
		response := newResponseWithBody(t, `{"name":"ubuntu"}`)

		err := response.UnmarshalBodyAsJson(example{})
		require.Error(t, err)
	})

	t.Run("target is a nil pointer", func(t *testing.T) {
		response := newResponseWithBody(t, `{"name":"ubuntu"}`)

		var target *example
		err := response.UnmarshalBodyAsJson(target)
		require.Error(t, err)
	})
}
