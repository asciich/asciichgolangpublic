package chatbotmessagehandler_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
)

func TestPingHandler(t *testing.T) {
	ctx := context.Background()

	for _, message := range []string{"ping", "PING", "  Ping\n"} {
		t.Run("matches and responds with pong for '"+message+"'", func(t *testing.T) {
			handler := chatbotmessagehandler.NewPingHandler()

			matches, err := handler.Matches(ctx, message)
			require.NoError(t, err)
			require.True(t, matches)

			response, err := handler.Handle(ctx, message)
			require.NoError(t, err)
			require.EqualValues(t, "pong", response)
		})
	}

	for _, message := range []string{"pong", "ping me later", ""} {
		t.Run("does not match '"+message+"'", func(t *testing.T) {
			handler := chatbotmessagehandler.NewPingHandler()

			matches, err := handler.Matches(ctx, message)
			require.NoError(t, err)
			require.False(t, matches)

			_, err = handler.Handle(ctx, message)
			require.ErrorIs(t, err, chatbotinterfaces.ErrNoMatchingHandler)
		})
	}
}

func TestTimeHandler(t *testing.T) {
	ctx := context.Background()

	fixedNow := time.Date(2026, 12, 12, 0, 27, 0, 0, time.UTC)
	options := &chatbotmessagehandleroptions.NewTimeHandlerOptions{
		Location: time.FixedZone("CET", 3600),
		Now:      func() time.Time { return fixedNow },
	}

	for _, message := range []string{"time", "Date", " NOW\n"} {
		t.Run("matches and responds with the time for '"+message+"'", func(t *testing.T) {
			handler := chatbotmessagehandler.NewTimeHandler(options)

			matches, err := handler.Matches(ctx, message)
			require.NoError(t, err)
			require.True(t, matches)

			response, err := handler.Handle(ctx, message)
			require.NoError(t, err)
			require.EqualValues(t, "2026-12-12T01:27:00+01:00", response)
		})
	}

	for _, message := range []string{"what time is it", "timer", ""} {
		t.Run("does not match '"+message+"'", func(t *testing.T) {
			handler := chatbotmessagehandler.NewTimeHandler(options)

			matches, err := handler.Matches(ctx, message)
			require.NoError(t, err)
			require.False(t, matches)

			_, err = handler.Handle(ctx, message)
			require.ErrorIs(t, err, chatbotinterfaces.ErrNoMatchingHandler)
		})
	}

	t.Run("nil options use the defaults", func(t *testing.T) {
		handler := chatbotmessagehandler.NewTimeHandler(nil)

		response, err := handler.Handle(ctx, "now")
		require.NoError(t, err)

		_, err = time.Parse(time.RFC3339, response)
		require.NoError(t, err)
	})
}

// undocumentedHandler works as usual but does not implement chatbotinterfaces.CommandDescriber.
type undocumentedHandler struct{}

func (undocumentedHandler) Matches(ctx context.Context, message string) (bool, error) {
	return message == "secret", nil
}

func (undocumentedHandler) Handle(ctx context.Context, message string) (string, error) {
	return "hidden", nil
}

func TestCommands(t *testing.T) {
	t.Run("ping handler describes its command", func(t *testing.T) {
		describer, ok := chatbotmessagehandler.NewPingHandler().(chatbotinterfaces.CommandDescriber)
		require.True(t, ok)

		commands := describer.Commands()
		require.Len(t, commands, 1)
		require.EqualValues(t, []string{"ping"}, commands[0].Triggers)
		require.NotEmpty(t, commands[0].Description)
	})

	t.Run("time handler describes its command", func(t *testing.T) {
		describer, ok := chatbotmessagehandler.NewTimeHandler(nil).(chatbotinterfaces.CommandDescriber)
		require.True(t, ok)

		commands := describer.Commands()
		require.Len(t, commands, 1)
		require.EqualValues(t, []string{"time", "date", "now"}, commands[0].Triggers)
		require.NotEmpty(t, commands[0].Description)
	})
}

func TestHelpHandler(t *testing.T) {
	ctx := context.Background()

	newHandler := func() chatbotinterfaces.MessageHandler {
		return chatbotmessagehandler.NewHelpHandler(&chatbotmessagehandleroptions.NewHelpHandlerOptions{
			Name:        "my-bot",
			Description: "A test bot.",
			MessageHandler: []chatbotinterfaces.MessageHandler{
				chatbotmessagehandler.NewPingHandler(),
				undocumentedHandler{},
				chatbotmessagehandler.NewTimeHandler(nil),
			},
		})
	}

	for _, message := range []string{"help", "?", "  HELP\n", " ? "} {
		t.Run("matches '"+message+"'", func(t *testing.T) {
			matches, err := newHandler().Matches(ctx, message)
			require.NoError(t, err)
			require.True(t, matches)
		})
	}

	for _, message := range []string{"help me", "??", "", "helpful"} {
		t.Run("does not match '"+message+"'", func(t *testing.T) {
			handler := newHandler()

			matches, err := handler.Matches(ctx, message)
			require.NoError(t, err)
			require.False(t, matches)

			_, err = handler.Handle(ctx, message)
			require.ErrorIs(t, err, chatbotinterfaces.ErrNoMatchingHandler)
		})
	}

	t.Run("name, description and the commands of the describing handlers are listed", func(t *testing.T) {
		response, err := newHandler().Handle(ctx, "help")
		require.NoError(t, err)

		expected := strings.Join([]string{
			"my-bot",
			"",
			"A test bot.",
			"",
			"Commands:",
			"",
			"- help, ?: Shows the name and description of the chatbot and the list of all commands.",
			"- ping: Responds with pong.",
			"- time, date, now: Responds with the current time (RFC 3339).",
		}, "\n")

		require.EqualValues(t, expected, response)
	})

	t.Run("handlers without description are not listed", func(t *testing.T) {
		response, err := newHandler().Handle(ctx, "?")
		require.NoError(t, err)
		require.NotContains(t, response, "secret")
		require.NotContains(t, response, "hidden")
	})

	t.Run("nil options use the defaults", func(t *testing.T) {
		response, err := chatbotmessagehandler.NewHelpHandler(nil).Handle(ctx, "help")
		require.NoError(t, err)

		expected := strings.Join([]string{
			"chatbot",
			"",
			"Commands:",
			"",
			"- help, ?: Shows the name and description of the chatbot and the list of all commands.",
		}, "\n")

		require.EqualValues(t, expected, response)
	})
}
