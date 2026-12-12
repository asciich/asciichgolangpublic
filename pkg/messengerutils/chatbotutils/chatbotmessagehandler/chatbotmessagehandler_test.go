package chatbotmessagehandler_test

import (
	"context"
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
