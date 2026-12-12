package chatbotutils_test

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

// exactHandler is a handler with an exact match. The message is not normalized.
type exactHandler struct {
	trigger  string
	response string
}

func (e *exactHandler) Matches(ctx context.Context, message string) (bool, error) {
	return message == e.trigger, nil
}

func (e *exactHandler) Handle(ctx context.Context, message string) (string, error) {
	return e.response, nil
}

func testHandlers() []chatbotinterfaces.MessageHandler {
	return []chatbotinterfaces.MessageHandler{
		chatbotmessagehandler.NewPingHandler(),
		chatbotmessagehandler.NewTimeHandler(nil),
	}
}

func getFreePort(t *testing.T) int {
	t.Helper()

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	return listener.Addr().(*net.TCPAddr).Port
}

// startBot runs a chatbot on a free port and returns the port and a stop function.
// The stop function stops the chatbot and validates it stopped without an error.
func startBot(t *testing.T, options *chatbotutilsoptions.NewChatBotOptions) (int, func()) {
	t.Helper()

	options.Webhook = true
	options.Port = getFreePort(t)

	bot, err := chatbotutils.NewChatbot(options)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	done := make(chan error, 1)
	go func() {
		done <- bot.Run(ctx)
	}()

	address := "127.0.0.1:" + strconv.Itoa(options.Port)
	require.Eventually(t, func() bool {
		conn, err := net.DialTimeout("tcp", address, 100*time.Millisecond)
		if err != nil {
			return false
		}

		conn.Close()
		return true
	}, 5*time.Second, 20*time.Millisecond)

	stop := func() {
		cancel()

		select {
		case err := <-done:
			require.NoError(t, err)
		case <-time.After(10 * time.Second):
			require.Fail(t, "Run did not stop after the context was cancelled.")
		}
	}

	return options.Port, stop
}

func getUrl(t *testing.T, port int, path string) string {
	t.Helper()

	ret, err := urlsutils.ParseUrlAsString(context.Background(), path, &urlsoptions.ParseOptions{
		DefaultScheme: "http",
		DefaultHost:   "127.0.0.1",
		DefaultPort:   port,
	})
	require.NoError(t, err)

	return ret
}

func postMessage(t *testing.T, port int, message string) (int, string) {
	t.Helper()

	response, err := http.Post(getUrl(t, port, chatbotutils.WebhookPath), "text/plain", strings.NewReader(message))
	require.NoError(t, err)
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return response.StatusCode, string(body)
}

func TestNewChatbot(t *testing.T) {
	t.Run("valid options", func(t *testing.T) {
		bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
			Webhook:        true,
			MessageHandler: testHandlers(),
		})
		require.NoError(t, err)
		require.NotNil(t, bot)
	})

	t.Run("nil options", func(t *testing.T) {
		bot, err := chatbotutils.NewChatbot(nil)
		require.Error(t, err)
		require.Nil(t, bot)
	})

	t.Run("no handler", func(t *testing.T) {
		bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{Webhook: true})
		require.Error(t, err)
		require.Nil(t, bot)
	})

	t.Run("no input channel", func(t *testing.T) {
		bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		require.Error(t, err)
		require.Nil(t, bot)
	})

	t.Run("metrics without webhook", func(t *testing.T) {
		bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
			Metrics:        true,
			MessageHandler: testHandlers(),
		})
		require.Error(t, err)
		require.Nil(t, bot)
	})

	t.Run("invalid port", func(t *testing.T) {
		bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
			Webhook:        true,
			Port:           70000,
			MessageHandler: testHandlers(),
		})
		require.Error(t, err)
		require.Nil(t, bot)
	})
}

func TestChatbot_Webhook(t *testing.T) {
	t.Run("ping is answered with pong using the relaxed match", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, body := postMessage(t, port, "  PING\n")
		require.EqualValues(t, http.StatusOK, status)
		require.EqualValues(t, "pong", body)
	})

	t.Run("time is answered with the current time", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, body := postMessage(t, port, "now")
		require.EqualValues(t, http.StatusOK, status)

		_, err := time.Parse(time.RFC3339, body)
		require.NoError(t, err)
	})

	t.Run("no matching handler results in 404", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, body := postMessage(t, port, "unknown message")
		require.EqualValues(t, http.StatusNotFound, status)
		require.Contains(t, body, chatbotinterfaces.ErrNoMatchingHandler.Error())
	})

	t.Run("GET results in 405", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		response, err := http.Get(getUrl(t, port, chatbotutils.WebhookPath))
		require.NoError(t, err)
		defer response.Body.Close()

		require.EqualValues(t, http.StatusMethodNotAllowed, response.StatusCode)
	})

	t.Run("message larger than 1 MiB results in 413", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, _ := postMessage(t, port, strings.Repeat("a", 1<<20+1))
		require.EqualValues(t, http.StatusRequestEntityTooLarge, status)
	})

	t.Run("first matching handler wins", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			MessageHandler: []chatbotinterfaces.MessageHandler{
				&exactHandler{trigger: "same", response: "first"},
				&exactHandler{trigger: "same", response: "second"},
			},
		})
		defer stop()

		status, body := postMessage(t, port, "same")
		require.EqualValues(t, http.StatusOK, status)
		require.EqualValues(t, "first", body)
	})

	t.Run("message is passed raw to the handlers", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			MessageHandler: []chatbotinterfaces.MessageHandler{
				&exactHandler{trigger: "TrigGer", response: "triggered"},
			},
		})
		defer stop()

		status, body := postMessage(t, port, "TrigGer")
		require.EqualValues(t, http.StatusOK, status)
		require.EqualValues(t, "triggered", body)

		for _, message := range []string{"trigger", " TrigGer ", "TrigGer\n"} {
			status, _ = postMessage(t, port, message)
			require.EqualValues(t, http.StatusNotFound, status, "message '%q' must not match", message)
		}
	})
}

func TestChatbot_Metrics(t *testing.T) {
	t.Run("metrics are exposed", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			Metrics:        true,
			MessageHandler: testHandlers(),
		})
		defer stop()

		status, _ := postMessage(t, port, "ping")
		require.EqualValues(t, http.StatusOK, status)

		status, _ = postMessage(t, port, "unknown message")
		require.EqualValues(t, http.StatusNotFound, status)

		response, err := http.Get(getUrl(t, port, chatbotutils.MetricsPath))
		require.NoError(t, err)
		defer response.Body.Close()
		require.EqualValues(t, http.StatusOK, response.StatusCode)

		bodyBytes, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		body := string(bodyBytes)

		require.Contains(t, body, `chatbot_requests_total{status="200"} 1`)
		require.Contains(t, body, `chatbot_requests_total{status="404"} 1`)
		require.Contains(t, body, `chatbot_request_duration_seconds{quantile="0.5"}`)
		require.Contains(t, body, `chatbot_request_duration_seconds{quantile="0.9"}`)
		require.Contains(t, body, `chatbot_request_duration_seconds{quantile="0.99"}`)
		require.Contains(t, body, `chatbot_request_duration_seconds_count 2`)
	})

	t.Run("metrics endpoint is not available if metrics are disabled", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		response, err := http.Get(getUrl(t, port, chatbotutils.MetricsPath))
		require.NoError(t, err)
		defer response.Body.Close()

		require.EqualValues(t, http.StatusNotFound, response.StatusCode)
	})
}

func TestChatbot_Run(t *testing.T) {
	t.Run("stops without error if the context is cancelled", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})

		stop() // Validates Run returned nil.

		_, err := net.DialTimeout("tcp", "127.0.0.1:"+strconv.Itoa(port), 500*time.Millisecond)
		require.Error(t, err, "The port must be closed after the chatbot stopped.")
	})
}

func TestChatbot_HealthEndpoints(t *testing.T) {
	get := func(t *testing.T, port int, path string) (int, string) {
		t.Helper()

		response, err := http.Get(getUrl(t, port, path))
		require.NoError(t, err)
		defer response.Body.Close()

		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)

		return response.StatusCode, string(body)
	}

	t.Run("healthz is ok", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, body := get(t, port, chatbotutils.HealthzPath)
		require.EqualValues(t, http.StatusOK, status)
		require.EqualValues(t, "ok", body)
	})

	t.Run("readyz is ok while the chatbot is running", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		require.Eventually(t, func() bool {
			status, body := get(t, port, chatbotutils.ReadyzPath)
			return status == http.StatusOK && body == "ok"
		}, 5*time.Second, 20*time.Millisecond)
	})

	t.Run("health endpoints are available with metrics enabled", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			Metrics:        true,
			MessageHandler: testHandlers(),
		})
		defer stop()

		status, _ := get(t, port, chatbotutils.HealthzPath)
		require.EqualValues(t, http.StatusOK, status)

		require.Eventually(t, func() bool {
			status, _ := get(t, port, chatbotutils.ReadyzPath)
			return status == http.StatusOK
		}, 5*time.Second, 20*time.Millisecond)
	})

	t.Run("POST results in 405", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		for _, path := range []string{chatbotutils.HealthzPath, chatbotutils.ReadyzPath} {
			response, err := http.Post(getUrl(t, port, path), "text/plain", strings.NewReader("ping"))
			require.NoError(t, err)
			response.Body.Close()

			require.EqualValues(t, http.StatusMethodNotAllowed, response.StatusCode, "path '%s'", path)
		}
	})

	t.Run("health endpoints are not counted in the metrics", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			Metrics:        true,
			MessageHandler: testHandlers(),
		})
		defer stop()

		status, _ := postMessage(t, port, "ping")
		require.EqualValues(t, http.StatusOK, status)

		for range 3 {
			get(t, port, chatbotutils.HealthzPath)
			get(t, port, chatbotutils.ReadyzPath)
		}

		_, body := get(t, port, chatbotutils.MetricsPath)
		require.Contains(t, body, `chatbot_requests_total{status="200"} 1`)
		require.Contains(t, body, `chatbot_request_duration_seconds_count 1`)
	})
}

// newZulipPayload returns a Zulip outgoing webhook payload like Zulip sends it.
func newZulipPayload(t *testing.T, data string, token string) string {
	t.Helper()

	ret, err := json.Marshal(map[string]any{
		"data":      data,
		"token":     token,
		"bot_email": "ping-bot-bot@chat.example.org",
		"trigger":   "direct_message",
		"message": map[string]any{
			"id":                163,
			"sender_email":      "user9@chat.example.org",
			"sender_full_name":  "Test User",
			"type":              "private",
			"content":           data,
			"rendered_content":  "<p>" + data + "</p>",
			"display_recipient": []map[string]any{{"id": 9, "email": "user9@chat.example.org"}},
		},
	})
	require.NoError(t, err)

	return string(ret)
}

func postJSON(t *testing.T, port int, payload string) (int, string, string) {
	t.Helper()

	response, err := http.Post(getUrl(t, port, chatbotutils.WebhookPath), "application/json", strings.NewReader(payload))
	require.NoError(t, err)
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	require.NoError(t, err)

	return response.StatusCode, response.Header.Get("Content-Type"), string(body)
}

func TestChatbot_Zulip(t *testing.T) {
	t.Run("ping is answered with a Zulip reply", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, contentType, body := postJSON(t, port, newZulipPayload(t, "ping", "secret"))
		require.EqualValues(t, http.StatusOK, status)
		require.Contains(t, contentType, "application/json")
		require.JSONEq(t, `{"content": "pong"}`, body)
	})

	t.Run("data is matched relaxed", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, _, body := postJSON(t, port, newZulipPayload(t, "  PING\n", "secret"))
		require.EqualValues(t, http.StatusOK, status)
		require.JSONEq(t, `{"content": "pong"}`, body)
	})

	t.Run("time is answered with a Zulip reply", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, _, body := postJSON(t, port, newZulipPayload(t, "now", "secret"))
		require.EqualValues(t, http.StatusOK, status)

		var reply map[string]string
		require.NoError(t, json.Unmarshal([]byte(body), &reply))

		_, err := time.Parse(time.RFC3339, reply["content"])
		require.NoError(t, err)
	})

	t.Run("empty response means no reply required", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			MessageHandler: []chatbotinterfaces.MessageHandler{
				&exactHandler{trigger: "silent", response: ""},
			},
		})
		defer stop()

		status, _, body := postJSON(t, port, newZulipPayload(t, "silent", "secret"))
		require.EqualValues(t, http.StatusOK, status)
		require.JSONEq(t, `{"response_not_required": true}`, body)
	})

	t.Run("no matching handler results in 404", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, _, body := postJSON(t, port, newZulipPayload(t, "unknown", "secret"))
		require.EqualValues(t, http.StatusNotFound, status)
		require.Contains(t, body, chatbotinterfaces.ErrNoMatchingHandler.Error())
	})

	t.Run("invalid JSON results in 400", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, _, _ := postJSON(t, port, "{not json")
		require.EqualValues(t, http.StatusBadRequest, status)
	})

	t.Run("JSON which is not a Zulip payload results in 400", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, _, _ := postJSON(t, port, `{"data": "ping"}`)
		require.EqualValues(t, http.StatusBadRequest, status)
	})

	t.Run("content type with charset is handled as Zulip", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		response, err := http.Post(
			getUrl(t, port, chatbotutils.WebhookPath),
			"application/json; charset=utf-8",
			strings.NewReader(newZulipPayload(t, "ping", "secret")),
		)
		require.NoError(t, err)
		defer response.Body.Close()

		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)

		require.EqualValues(t, http.StatusOK, response.StatusCode)
		require.JSONEq(t, `{"content": "pong"}`, string(body))
	})
}

func TestChatbot_ZulipToken(t *testing.T) {
	t.Run("matching token is accepted", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			ZulipToken:     "secret",
			MessageHandler: testHandlers(),
		})
		defer stop()

		status, _, body := postJSON(t, port, newZulipPayload(t, "ping", "secret"))
		require.EqualValues(t, http.StatusOK, status)
		require.JSONEq(t, `{"content": "pong"}`, body)
	})

	t.Run("wrong token results in 401", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			ZulipToken:     "secret",
			MessageHandler: testHandlers(),
		})
		defer stop()

		status, _, _ := postJSON(t, port, newZulipPayload(t, "ping", "wrong"))
		require.EqualValues(t, http.StatusUnauthorized, status)
	})

	t.Run("missing token results in 401", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			ZulipToken:     "secret",
			MessageHandler: testHandlers(),
		})
		defer stop()

		status, _, _ := postJSON(t, port, newZulipPayload(t, "ping", ""))
		require.EqualValues(t, http.StatusUnauthorized, status)
	})

	t.Run("plain text is not affected by the Zulip token", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{
			ZulipToken:     "secret",
			MessageHandler: testHandlers(),
		})
		defer stop()

		status, body := postMessage(t, port, "ping")
		require.EqualValues(t, http.StatusOK, status)
		require.EqualValues(t, "pong", body)
	})

	t.Run("token is not checked if none is configured", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		status, _, _ := postJSON(t, port, newZulipPayload(t, "ping", "anything"))
		require.EqualValues(t, http.StatusOK, status)
	})
}

func TestChatbot_Help(t *testing.T) {
	newOptions := func() *chatbotutilsoptions.NewChatBotOptions {
		return &chatbotutilsoptions.NewChatBotOptions{
			Name:           "test-bot",
			Description:    "A test bot.",
			MessageHandler: testHandlers(),
		}
	}

	expected := strings.Join([]string{
		"test-bot",
		"",
		"A test bot.",
		"",
		"Commands:",
		"",
		"- help, ?: Shows the name and description of the chatbot and the list of all commands.",
		"- ping: Responds with pong.",
		"- time, date, now: Responds with the current time (RFC 3339).",
	}, "\n")

	t.Run("help lists name, description and commands", func(t *testing.T) {
		port, stop := startBot(t, newOptions())
		defer stop()

		status, body := postMessage(t, port, "help")
		require.EqualValues(t, http.StatusOK, status)
		require.EqualValues(t, expected, body)
	})

	t.Run("question mark is the same as help", func(t *testing.T) {
		port, stop := startBot(t, newOptions())
		defer stop()

		status, body := postMessage(t, port, " ?\n")
		require.EqualValues(t, http.StatusOK, status)
		require.EqualValues(t, expected, body)
	})

	t.Run("defaults for name and description", func(t *testing.T) {
		port, stop := startBot(t, &chatbotutilsoptions.NewChatBotOptions{MessageHandler: testHandlers()})
		defer stop()

		_, body := postMessage(t, port, "help")
		require.True(t, strings.HasPrefix(body, "chatbot\n\nA simple stateless chatbot.\n\nCommands:"), body)
	})

	t.Run("help is also available for Zulip", func(t *testing.T) {
		port, stop := startBot(t, newOptions())
		defer stop()

		status, _, body := postJSON(t, port, newZulipPayload(t, "help", "secret"))
		require.EqualValues(t, http.StatusOK, status)

		var reply map[string]string
		require.NoError(t, json.Unmarshal([]byte(body), &reply))
		require.EqualValues(t, expected, reply["content"])
	})

	t.Run("a custom handler can not shadow help", func(t *testing.T) {
		options := newOptions()
		options.MessageHandler = []chatbotinterfaces.MessageHandler{
			&exactHandler{trigger: "help", response: "custom"},
		}

		port, stop := startBot(t, options)
		defer stop()

		_, body := postMessage(t, port, "help")
		require.NotEqual(t, "custom", body)
		require.True(t, strings.HasPrefix(body, "test-bot\n"), body)
	})

	t.Run("handlers without description are not listed", func(t *testing.T) {
		options := newOptions()
		options.MessageHandler = []chatbotinterfaces.MessageHandler{
			&exactHandler{trigger: "TrigGer", response: "triggered"},
		}

		port, stop := startBot(t, options)
		defer stop()

		_, body := postMessage(t, port, "help")
		require.NotContains(t, body, "TrigGer")
	})
}
