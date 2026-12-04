package httpgeneric_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
)

func Test_ParseRawHttpHeaders(t *testing.T) {
	t.Run("simple response", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte(
			"HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nDocker-Content-Digest: sha256:abc\r\n\r\n",
		))
		require.NoError(t, err)
		require.EqualValues(t, "text/plain", headers.Get("Content-Type"))
		require.EqualValues(t, "sha256:abc", headers.Get("Docker-Content-Digest"))
	})

	t.Run("line endings with only LF", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte("HTTP/1.1 200 OK\nX-Test: value\n\n"))
		require.NoError(t, err)
		require.EqualValues(t, "value", headers.Get("X-Test"))
	})

	t.Run("http2 with lowercase names and without reason phrase", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte(
			"HTTP/2 200 \r\ncontent-type: application/json\r\ndocker-content-digest: sha256:abc\r\n\r\n",
		))
		require.NoError(t, err)
		require.EqualValues(t, "application/json", headers.Get("Content-Type"))
		require.EqualValues(t, "sha256:abc", headers.Get("Docker-Content-Digest"))
	})

	t.Run("values containing colons", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte(
			"HTTP/1.1 200 OK\r\nDate: Thu, 03 Dec 2026 21:34:00 GMT\r\nLink: <http://localhost:5000/next>; rel=\"next\"\r\n\r\n",
		))
		require.NoError(t, err)
		require.EqualValues(t, "Thu, 03 Dec 2026 21:34:00 GMT", headers.Get("Date"))
		require.EqualValues(t, `<http://localhost:5000/next>; rel="next"`, headers.Get("Link"))
	})

	t.Run("multiple headers with the same name keep their order", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte(
			"HTTP/1.1 200 OK\r\nX-Multi: one\r\nX-Multi: two\r\n\r\n",
		))
		require.NoError(t, err)
		require.EqualValues(t, []string{"one", "two"}, headers.Values("X-Multi"))
	})

	t.Run("empty value", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte("HTTP/1.1 200 OK\r\nX-Empty:\r\n\r\n"))
		require.NoError(t, err)
		require.Len(t, headers.Values("X-Empty"), 1)
		require.EqualValues(t, "", headers.Get("X-Empty"))
	})

	t.Run("continue block before the final response", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte(
			"HTTP/1.1 100 Continue\r\n\r\nHTTP/1.1 200 OK\r\nX-Final: yes\r\n\r\n",
		))
		require.NoError(t, err)
		require.EqualValues(t, "yes", headers.Get("X-Final"))
	})

	t.Run("redirect: only the last block is returned", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte(
			"HTTP/1.1 302 Found\r\nLocation: /final\r\nX-Redirect: yes\r\n\r\nHTTP/1.1 200 OK\r\nX-Final: yes\r\n\r\n",
		))
		require.NoError(t, err)
		require.EqualValues(t, "yes", headers.Get("X-Final"))
		require.False(t, len(headers.Values("X-Redirect")) > 0)
		require.False(t, len(headers.Values("Location")) > 0)
	})

	t.Run("line folding", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte(
			"HTTP/1.1 200 OK\r\nX-Folded: first\r\n second\r\nX-After: x\r\n\r\n",
		))
		require.NoError(t, err)
		require.EqualValues(t, "first second", headers.Get("X-Folded"))
		require.EqualValues(t, "x", headers.Get("X-After"))
	})

	t.Run("response without headers", func(t *testing.T) {
		headers, err := httpgeneric.ParseRawHttpHeaders([]byte("HTTP/1.1 204 No Content\r\n\r\n"))
		require.NoError(t, err)
		require.Empty(t, headers)
	})

	t.Run("empty input", func(t *testing.T) {
		_, err := httpgeneric.ParseRawHttpHeaders([]byte{})
		require.Error(t, err)
	})

	t.Run("no status line", func(t *testing.T) {
		_, err := httpgeneric.ParseRawHttpHeaders([]byte("X-Test: value\r\n\r\n"))
		require.Error(t, err)
	})

	t.Run("line without colon", func(t *testing.T) {
		_, err := httpgeneric.ParseRawHttpHeaders([]byte("HTTP/1.1 200 OK\r\nthis is not a header\r\n\r\n"))
		require.Error(t, err)
	})

	t.Run("continuation line without preceding header", func(t *testing.T) {
		_, err := httpgeneric.ParseRawHttpHeaders([]byte("HTTP/1.1 200 OK\r\n continued\r\n\r\n"))
		require.Error(t, err)
	})
}
