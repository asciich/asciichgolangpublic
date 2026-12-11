package chatbotutils_test

import (
	"context"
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
