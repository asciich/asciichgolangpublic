package ollamautils_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils/ollamautils"
)

func TestGetUrlParseOptions(t *testing.T) {
	options := ollamautils.GetUrlParseOptions()

	require.NotNil(t, options)
	require.Equal(t, "http", options.DefaultScheme)
	require.Equal(t, "localhost", options.DefaultHost)
	require.Equal(t, ollamautils.GetDefaultPort(), options.DefaultPort)
}

// TestPromptOptions_GetGenerateUrl validates the acceptance table of
// ollamacmd.spec.md. The BaseUrl is what the send-prompt command resolves
// from the '--host' flag and the OPENAI_BASE_URL env var.
func TestPromptOptions_GetGenerateUrl(t *testing.T) {
	tests := []struct {
		name        string
		baseUrl     string
		expectedUrl string
	}{
		{
			name:        "empty base url uses all defaults",
			baseUrl:     "",
			expectedUrl: "http://localhost:11434/api/generate",
		},
		{
			name:        "host without scheme and port gets defaults",
			baseUrl:     "localhost",
			expectedUrl: "http://localhost:11434/api/generate",
		},
		{
			name:        "host with explicit port keeps the port",
			baseUrl:     "localhost:443",
			expectedUrl: "http://localhost:443/api/generate",
		},
		{
			name:        "host without scheme gets default scheme and default port",
			baseUrl:     "ollama.example.com",
			expectedUrl: "http://ollama.example.com:11434/api/generate",
		},
		{
			name:        "host with explicit port is never overridden",
			baseUrl:     "ollama.example.com:12345",
			expectedUrl: "http://ollama.example.com:12345/api/generate",
		},
		{
			name:        "host with scheme but without port gets default port",
			baseUrl:     "http://ollama.example.com",
			expectedUrl: "http://ollama.example.com:11434/api/generate",
		},
		{
			name:        "host with https scheme and explicit port is kept",
			baseUrl:     "https://ollama.example.com:8443",
			expectedUrl: "https://ollama.example.com:8443/api/generate",
		},
		{
			name:        "path in base url is replaced by the generate endpoint",
			baseUrl:     "http://h:1/v1",
			expectedUrl: "http://h:1/api/generate",
		},
	}

	for _, testcase := range tests {
		t.Run(testcase.name, func(t *testing.T) {
			ctx := context.Background()

			options := &ollamautils.PromptOptions{
				BaseUrl: testcase.baseUrl,
			}

			url, err := options.GetGenerateUrl(ctx)
			require.NoError(t, err)

			require.Equal(t, testcase.expectedUrl, url)
		})
	}
}

func TestPromptOptions_GetBaseUrl(t *testing.T) {
	t.Run("host flag has precedence over the env var", func(t *testing.T) {
		t.Setenv("OPENAI_BASE_URL", "http://b")

		ret, err := ollamautils.GetBaseUrl(context.Background(), "a")
		require.NoError(t, err)
		require.Equal(t, "a", ret)
	})

	t.Run("env var is used if no host flag is set", func(t *testing.T) {
		t.Setenv("OPENAI_BASE_URL", "http://h:1/v1")

		ret, err := ollamautils.GetBaseUrl(context.Background(), "")
		require.NoError(t, err)
		require.Equal(t, "http://h:1/v1", ret)
	})

	t.Run("empty result if neither host flag nor env var is set", func(t *testing.T) {
		t.Setenv("OPENAI_BASE_URL", "")

		ret, err := ollamautils.GetBaseUrl(context.Background(), "")
		require.NoError(t, err)
		require.Equal(t, "", ret)
	})
}

func TestPromptOptions_GetGenerateUrl_ResolvedFromEnvVar(t *testing.T) {
	t.Setenv("OPENAI_BASE_URL", "http://h:1/v1")

	ctx := context.Background()

	baseUrl, err := ollamautils.GetBaseUrl(ctx, "")
	require.NoError(t, err)

	options := &ollamautils.PromptOptions{
		BaseUrl: baseUrl,
	}

	url, err := options.GetGenerateUrl(ctx)
	require.NoError(t, err)

	require.Equal(t, "http://h:1/api/generate", url)
}

func TestPromptOptions_GetGenerateUrl_EmptyBaseUrlUsesParseOptions(t *testing.T) {
	ctx := context.Background()

	options := &ollamautils.PromptOptions{}

	url, err := options.GetGenerateUrl(ctx)
	require.NoError(t, err)

	require.Equal(t, "http://localhost:11434/api/generate", url)
}

func TestPromptOptions_GetDeepCopy(t *testing.T) {
	options := &ollamautils.PromptOptions{
		BaseUrl:    "http://localhost:11434",
		ApiKey:     "secret-key",
		ModelName:  "TinyLlama",
		ImagePaths: []string{"/tmp/image1.png", "/tmp/image2.png"},
		System:     "You are a helpful assistant.",
	}

	deepCopy := options.GetDeepCopy()

	require.Equal(t, *options, *deepCopy)

	deepCopy.BaseUrl = "http://other:1234"
	deepCopy.ImagePaths[0] = "/tmp/changed.png"

	require.Equal(t, "http://localhost:11434", options.BaseUrl)
	require.Equal(t, "/tmp/image1.png", options.ImagePaths[0])
}

// TestSendPrompt validates SendPrompt against a fake ollama server:
// the endpoint path, the path replacement, the authorization header and
// the http status handling.
func TestSendPrompt(t *testing.T) {
	t.Run("posts to /api/generate on the server root and returns the response", func(t *testing.T) {
		var requestedPath string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestedPath = r.URL.Path

			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"model":    "TinyLlama",
				"response": "hello back",
				"done":     true,
			}))
		}))
		defer server.Close()

		response, err := ollamautils.SendPrompt(
			context.Background(),
			"hello ollama",
			&ollamautils.PromptOptions{
				BaseUrl: server.URL,
			},
		)
		require.NoError(t, err)

		require.Equal(t, "/api/generate", requestedPath)
		require.Equal(t, "hello back", response)
	})

	t.Run("replaces a path of the base url", func(t *testing.T) {
		var requestedPath string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			requestedPath = r.URL.Path

			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"model":    "TinyLlama",
				"response": "hello back",
				"done":     true,
			}))
		}))
		defer server.Close()

		baseUrl := strings.TrimSuffix(server.URL, "/") + "/v1"

		_, err := ollamautils.SendPrompt(
			context.Background(),
			"hello ollama",
			&ollamautils.PromptOptions{
				BaseUrl: baseUrl,
			},
		)
		require.NoError(t, err)

		require.Equal(t, "/api/generate", requestedPath)
	})

	t.Run("sends no authorization header if no api key is set", func(t *testing.T) {
		authorizationHeader := "unset"
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorizationHeader = r.Header.Get("Authorization")

			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"model":    "TinyLlama",
				"response": "hello back",
				"done":     true,
			}))
		}))
		defer server.Close()

		_, err := ollamautils.SendPrompt(
			context.Background(),
			"hello ollama",
			&ollamautils.PromptOptions{
				BaseUrl: server.URL,
			},
		)
		require.NoError(t, err)

		require.Equal(t, "", authorizationHeader)
	})

	t.Run("sends bearer authorization header if an api key is set", func(t *testing.T) {
		authorizationHeader := ""
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authorizationHeader = r.Header.Get("Authorization")

			w.Header().Set("Content-Type", "application/json")
			require.NoError(t, json.NewEncoder(w).Encode(map[string]any{
				"model":    "TinyLlama",
				"response": "hello back",
				"done":     true,
			}))
		}))
		defer server.Close()

		_, err := ollamautils.SendPrompt(
			context.Background(),
			"hello ollama",
			&ollamautils.PromptOptions{
				BaseUrl: server.URL,
				ApiKey:  "secret-key",
			},
		)
		require.NoError(t, err)

		require.Equal(t, "Bearer secret-key", authorizationHeader)
	})

	t.Run("returns an error containing the status code on a non 2xx response", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "upstream error", http.StatusInternalServerError)
		}))
		defer server.Close()

		_, err := ollamautils.SendPrompt(
			context.Background(),
			"hello ollama",
			&ollamautils.PromptOptions{
				BaseUrl: server.URL,
			},
		)

		require.Error(t, err)
		require.Contains(t, err.Error(), "500")
	})

	t.Run("returns an error for an empty prompt", func(t *testing.T) {
		_, err := ollamautils.SendPrompt(
			context.Background(),
			"",
			&ollamautils.PromptOptions{
				BaseUrl: "http://localhost:11434",
			},
		)

		require.Error(t, err)
	})
}
