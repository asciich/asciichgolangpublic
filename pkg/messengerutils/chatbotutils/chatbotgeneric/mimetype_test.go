package chatbotgeneric_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotgeneric"
)

func TestMimeType(t *testing.T) {
	t.Run("mime type is returned", func(t *testing.T) {
		ctx := chatbotgeneric.WithMimeType(context.Background(), "text/plain; charset=utf-8")
		require.EqualValues(t, "text/plain; charset=utf-8", chatbotgeneric.GetMimeType(ctx))
	})

	t.Run("empty if not set", func(t *testing.T) {
		require.EqualValues(t, "", chatbotgeneric.GetMimeType(context.Background()))
	})

	t.Run("child context overrides and parent stays unchanged", func(t *testing.T) {
		parent := chatbotgeneric.WithMimeType(context.Background(), "text/plain")
		child := chatbotgeneric.WithMimeType(parent, "application/json")

		require.EqualValues(t, "text/plain", chatbotgeneric.GetMimeType(parent))
		require.EqualValues(t, "application/json", chatbotgeneric.GetMimeType(child))
	})
}
