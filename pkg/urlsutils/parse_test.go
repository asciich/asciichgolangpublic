package urlsutils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

type parseTestCase struct {
	name     string
	input    string
	expected string
}

func runParseTestCases(t *testing.T, options *urlsoptions.ParseOptions, testCases []parseTestCase) {
	t.Helper()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()

			u, err := urlsutils.ParseUrl(ctx, tc.input, options)
			require.NoError(t, err)
			require.Equal(t, tc.expected, u.String())
		})
	}
}

// runParseAsStringTestCases runs the same cases against ParseUrlAsString.
func runParseAsStringTestCases(t *testing.T, options *urlsoptions.ParseOptions, testCases []parseTestCase) {
	t.Helper()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()

			s, err := urlsutils.ParseUrlAsString(ctx, tc.input, options)
			require.NoError(t, err)
			require.Equal(t, tc.expected, s)
		})
	}
}

var schemeAndHostDefaultsOptions = &urlsoptions.ParseOptions{
	DefaultScheme: "https",
	DefaultHost:   "localhost",
}

var schemeAndHostDefaultsTestCases = []parseTestCase{
	{"empty string", "", "https://localhost"},
	{"hostname only", "localhost", "https://localhost"},
	{"other hostname", "example.com", "https://example.com"},
	{"explicit scheme is kept", "http://localhost", "http://localhost"},
	{"path only", "/api/v1", "https://localhost/api/v1"},
	{"protocol relative", "//example.com", "https://example.com"},
	{"hostname with port", "example.com:8080", "https://example.com:8080"},
	{"path query and fragment", "example.com/docs?q=go#top", "https://example.com/docs?q=go#top"},
	{"IPv6 with path", "[::1]/health", "https://[::1]/health"},
	{"surrounding whitespace is trimmed", "  example.com  ", "https://example.com"},
	{"userinfo is preserved", "user:pw@example.com/x", "https://user:pw@example.com/x"},
}

var schemeHostAndPortDefaultsOptions = &urlsoptions.ParseOptions{
	DefaultScheme: "http",
	DefaultHost:   "example.org",
	DefaultPort:   8080,
}

var schemeHostAndPortDefaultsTestCases = []parseTestCase{
	{"empty string", "", "http://example.org:8080"},
	{"hostname only", "localhost", "http://localhost:8080"},
	{"explicit http scheme", "http://localhost", "http://localhost:8080"},
	{"explicit https scheme", "https://localhost", "https://localhost:8080"},
	{"explicit port is kept", "localhost:3000", "http://localhost:3000"},
	{"explicit scheme and port are kept", "https://localhost:9443/x", "https://localhost:9443/x"},
	{"port only", ":3000", "http://example.org:3000"},
	{"path only", "/status", "http://example.org:8080/status"},
	{"IPv6", "[::1]", "http://[::1]:8080"},
	{"IPv6 with explicit port", "[::1]:9000", "http://[::1]:9000"},
	{"userinfo is preserved", "https://user:pw@example.com/x", "https://user:pw@example.com:8080/x"},
}

func Test_ParseUrl_SchemeAndHostDefaults(t *testing.T) {
	runParseTestCases(t, schemeAndHostDefaultsOptions, schemeAndHostDefaultsTestCases)
}

func Test_ParseUrl_SchemeHostAndPortDefaults(t *testing.T) {
	runParseTestCases(t, schemeHostAndPortDefaultsOptions, schemeHostAndPortDefaultsTestCases)
}

func Test_ParseUrl_OnlyPortDefault(t *testing.T) {
	options := &urlsoptions.ParseOptions{DefaultPort: 8443}

	runParseTestCases(t, options, []parseTestCase{
		{"port is added", "https://example.com", "https://example.com:8443"},
		{"explicit port is kept", "https://example.com:443", "https://example.com:443"},
	})

	t.Run("empty string is an error", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "", options)
		require.ErrorIs(t, err, urlsutils.ErrEmptyURL)
		require.Nil(t, u)
	})
}

func Test_ParseUrl_NoDefaults(t *testing.T) {
	for _, impl := range []struct {
		name    string
		options *urlsoptions.ParseOptions
	}{
		{"nil options", nil},
		{"empty options", &urlsoptions.ParseOptions{}},
	} {
		t.Run(impl.name+" keeps a complete URL", func(t *testing.T) {
			u, err := urlsutils.ParseUrl(context.Background(), "https://example.com", impl.options)
			require.NoError(t, err)
			require.Equal(t, "https://example.com", u.String())
		})

		t.Run(impl.name+" rejects an empty string", func(t *testing.T) {
			u, err := urlsutils.ParseUrl(context.Background(), "", impl.options)
			require.ErrorIs(t, err, urlsutils.ErrEmptyURL)
			require.Nil(t, u)
		})

		t.Run(impl.name+" rejects only whitespace", func(t *testing.T) {
			u, err := urlsutils.ParseUrl(context.Background(), "   ", impl.options)
			require.ErrorIs(t, err, urlsutils.ErrEmptyURL)
			require.Nil(t, u)
		})

		t.Run(impl.name+" rejects an invalid host", func(t *testing.T) {
			u, err := urlsutils.ParseUrl(context.Background(), "http://exa mple.com", impl.options)
			require.Error(t, err)
			require.Nil(t, u)
		})

		t.Run(impl.name+" rejects a hostname without scheme", func(t *testing.T) {
			u, err := urlsutils.ParseUrl(context.Background(), "localhost", impl.options)
			require.ErrorIs(t, err, urlsutils.ErrMissingScheme)
			require.Nil(t, u)
		})

		t.Run(impl.name+" rejects a missing host", func(t *testing.T) {
			u, err := urlsutils.ParseUrl(context.Background(), "https:///path", impl.options)
			require.ErrorIs(t, err, urlsutils.ErrMissingHost)
			require.Nil(t, u)
		})
	}
}

func Test_ParseUrl_InvalidInput(t *testing.T) {
	options := &urlsoptions.ParseOptions{DefaultScheme: "https"}

	t.Run("port is not a number", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "example.com:abc", options)
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Nil(t, u)
	})

	t.Run("port is too large", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "example.com:65536", options)
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Nil(t, u)
	})

	t.Run("port is zero", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "example.com:0", options)
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Nil(t, u)
	})

	t.Run("IPv6 without brackets", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "::1", options)
		require.Error(t, err)
		require.Nil(t, u)
	})

	t.Run("IPv6 with missing closing bracket", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "[::1", options)
		require.Error(t, err)
		require.Nil(t, u)
	})

	t.Run("invalid IPv6 address", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "[not-an-ip:x]", options)
		require.Error(t, err)
		require.Nil(t, u)
	})
}

func Test_ParseUrl_InvalidOptions(t *testing.T) {
	t.Run("negative default port", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "https://example.com", &urlsoptions.ParseOptions{DefaultPort: -1})
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Nil(t, u)
	})

	t.Run("too large default port", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "https://example.com", &urlsoptions.ParseOptions{DefaultPort: 65536})
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Nil(t, u)
	})

	t.Run("invalid default scheme", func(t *testing.T) {
		u, err := urlsutils.ParseUrl(context.Background(), "example.com", &urlsoptions.ParseOptions{DefaultScheme: "ht tp"})
		require.Error(t, err)
		require.Nil(t, u)
	})
}

func Test_ParseUrl_Context(t *testing.T) {
	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		u, err := urlsutils.ParseUrl(ctx, "https://example.com", nil)
		require.ErrorIs(t, err, context.Canceled)
		require.Nil(t, u)
	})

	t.Run("nil context", func(t *testing.T) {
		//nolint:staticcheck // A nil context is passed on purpose.
		u, err := urlsutils.ParseUrl(nil, "https://example.com", nil)
		require.Error(t, err)
		require.Nil(t, u)
	})
}

func Test_ParseUrlAsString_SchemeAndHostDefaults(t *testing.T) {
	runParseAsStringTestCases(t, schemeAndHostDefaultsOptions, schemeAndHostDefaultsTestCases)
}

func Test_ParseUrlAsString_SchemeHostAndPortDefaults(t *testing.T) {
	runParseAsStringTestCases(t, schemeHostAndPortDefaultsOptions, schemeHostAndPortDefaultsTestCases)
}

func Test_ParseUrlAsString_OnlyPortDefault(t *testing.T) {
	options := &urlsoptions.ParseOptions{DefaultPort: 8443}

	runParseAsStringTestCases(t, options, []parseTestCase{
		{"port is added", "https://example.com", "https://example.com:8443"},
		{"explicit port is kept", "https://example.com:443", "https://example.com:443"},
	})

	t.Run("empty string is an error", func(t *testing.T) {
		s, err := urlsutils.ParseUrlAsString(context.Background(), "", options)
		require.ErrorIs(t, err, urlsutils.ErrEmptyURL)
		require.Empty(t, s)
	})
}

func Test_ParseUrlAsString_IsSameAsParseUrlString(t *testing.T) {
	groups := []struct {
		name      string
		options   *urlsoptions.ParseOptions
		testCases []parseTestCase
	}{
		{"scheme and host defaults", schemeAndHostDefaultsOptions, schemeAndHostDefaultsTestCases},
		{"scheme host and port defaults", schemeHostAndPortDefaultsOptions, schemeHostAndPortDefaultsTestCases},
	}

	for _, group := range groups {
		for _, tc := range group.testCases {
			t.Run(group.name+": "+tc.name, func(t *testing.T) {
				ctx := context.Background()

				u, err := urlsutils.ParseUrl(ctx, tc.input, group.options)
				require.NoError(t, err)

				s, err := urlsutils.ParseUrlAsString(ctx, tc.input, group.options)
				require.NoError(t, err)

				require.Equal(t, u.String(), s)
			})
		}
	}
}

func Test_ParseUrlAsString_NoDefaults(t *testing.T) {
	for _, impl := range []struct {
		name    string
		options *urlsoptions.ParseOptions
	}{
		{"nil options", nil},
		{"empty options", &urlsoptions.ParseOptions{}},
	} {
		t.Run(impl.name+" keeps a complete URL", func(t *testing.T) {
			s, err := urlsutils.ParseUrlAsString(context.Background(), "https://example.com", impl.options)
			require.NoError(t, err)
			require.Equal(t, "https://example.com", s)
		})

		t.Run(impl.name+" rejects an empty string", func(t *testing.T) {
			s, err := urlsutils.ParseUrlAsString(context.Background(), "", impl.options)
			require.ErrorIs(t, err, urlsutils.ErrEmptyURL)
			require.Empty(t, s)
		})

		t.Run(impl.name+" rejects a hostname without scheme", func(t *testing.T) {
			s, err := urlsutils.ParseUrlAsString(context.Background(), "localhost", impl.options)
			require.ErrorIs(t, err, urlsutils.ErrMissingScheme)
			require.Empty(t, s)
		})

		t.Run(impl.name+" rejects a missing host", func(t *testing.T) {
			s, err := urlsutils.ParseUrlAsString(context.Background(), "https:///path", impl.options)
			require.ErrorIs(t, err, urlsutils.ErrMissingHost)
			require.Empty(t, s)
		})

		t.Run(impl.name+" rejects an invalid host", func(t *testing.T) {
			s, err := urlsutils.ParseUrlAsString(context.Background(), "http://exa mple.com", impl.options)
			require.Error(t, err)
			require.Empty(t, s)
		})
	}
}

func Test_ParseUrlAsString_InvalidInput(t *testing.T) {
	options := &urlsoptions.ParseOptions{DefaultScheme: "https"}

	t.Run("port is not a number", func(t *testing.T) {
		s, err := urlsutils.ParseUrlAsString(context.Background(), "example.com:abc", options)
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Empty(t, s)
	})

	t.Run("port is too large", func(t *testing.T) {
		s, err := urlsutils.ParseUrlAsString(context.Background(), "example.com:65536", options)
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Empty(t, s)
	})

	t.Run("IPv6 without brackets", func(t *testing.T) {
		s, err := urlsutils.ParseUrlAsString(context.Background(), "::1", options)
		require.Error(t, err)
		require.Empty(t, s)
	})
}

func Test_ParseUrlAsString_InvalidOptions(t *testing.T) {
	t.Run("negative default port", func(t *testing.T) {
		s, err := urlsutils.ParseUrlAsString(context.Background(), "https://example.com", &urlsoptions.ParseOptions{DefaultPort: -1})
		require.ErrorIs(t, err, urlsutils.ErrInvalidPort)
		require.Empty(t, s)
	})

	t.Run("invalid default scheme", func(t *testing.T) {
		s, err := urlsutils.ParseUrlAsString(context.Background(), "example.com", &urlsoptions.ParseOptions{DefaultScheme: "ht tp"})
		require.Error(t, err)
		require.Empty(t, s)
	})
}

func Test_ParseUrlAsString_Context(t *testing.T) {
	t.Run("cancelled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		s, err := urlsutils.ParseUrlAsString(ctx, "https://example.com", nil)
		require.ErrorIs(t, err, context.Canceled)
		require.Empty(t, s)
	})

	t.Run("nil context", func(t *testing.T) {
		//nolint:staticcheck // A nil context is passed on purpose.
		s, err := urlsutils.ParseUrlAsString(nil, "https://example.com", nil)
		require.Error(t, err)
		require.Empty(t, s)
	})
}
