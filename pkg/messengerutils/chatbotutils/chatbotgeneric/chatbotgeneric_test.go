package chatbotgeneric_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotgeneric"
)

func TestMatchRelaxed(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		require.True(t, chatbotgeneric.MatchRelaxed("ping", "ping"))
	})

	t.Run("ignore case", func(t *testing.T) {
		require.True(t, chatbotgeneric.MatchRelaxed("PiNg", "ping"))
	})

	t.Run("strip whitespace", func(t *testing.T) {
		require.True(t, chatbotgeneric.MatchRelaxed("  ping\n", "ping"))
	})

	t.Run("expected value is normalized too", func(t *testing.T) {
		require.True(t, chatbotgeneric.MatchRelaxed("ping", " PING "))
	})

	t.Run("one of multiple expected values", func(t *testing.T) {
		require.True(t, chatbotgeneric.MatchRelaxed("Now", "time", "date", "now"))
	})

	t.Run("whole message must match", func(t *testing.T) {
		require.False(t, chatbotgeneric.MatchRelaxed("ping me later", "ping"))
	})

	t.Run("contained word does not match", func(t *testing.T) {
		require.False(t, chatbotgeneric.MatchRelaxed("what time is it", "time"))
	})

	t.Run("no expected value", func(t *testing.T) {
		require.False(t, chatbotgeneric.MatchRelaxed("ping"))
	})

	t.Run("different message", func(t *testing.T) {
		require.False(t, chatbotgeneric.MatchRelaxed("pong", "ping"))
	})

	t.Run("empty message", func(t *testing.T) {
		require.False(t, chatbotgeneric.MatchRelaxed("", "ping"))
	})
}
