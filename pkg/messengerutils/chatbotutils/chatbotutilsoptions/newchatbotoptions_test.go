package chatbotutilsoptions_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
)

type dummyHandler struct{}

func (dummyHandler) Matches(ctx context.Context, message string) (bool, error) {
	return true, nil
}

func (dummyHandler) Handle(ctx context.Context, message string) (string, error) {
	return "ok", nil
}

func validOptions() *chatbotutilsoptions.NewChatBotOptions {
	return &chatbotutilsoptions.NewChatBotOptions{
		Webhook:        true,
		MessageHandler: []chatbotinterfaces.MessageHandler{dummyHandler{}},
	}
}

func TestNewChatBotOptions_Validate(t *testing.T) {
	t.Run("valid", func(t *testing.T) {
		require.NoError(t, validOptions().Validate())
	})

	t.Run("valid with metrics and port", func(t *testing.T) {
		options := validOptions()
		options.Metrics = true
		options.Port = 9000

		require.NoError(t, options.Validate())
	})

	t.Run("nil options", func(t *testing.T) {
		var options *chatbotutilsoptions.NewChatBotOptions

		require.Error(t, options.Validate())
	})

	t.Run("metrics without webhook", func(t *testing.T) {
		options := validOptions()
		options.Webhook = false
		options.Metrics = true

		require.Error(t, options.Validate())
	})

	t.Run("no input channel", func(t *testing.T) {
		options := validOptions()
		options.Webhook = false

		require.Error(t, options.Validate())
	})

	t.Run("negative port", func(t *testing.T) {
		options := validOptions()
		options.Port = -1

		require.Error(t, options.Validate())
	})

	t.Run("port too high", func(t *testing.T) {
		options := validOptions()
		options.Port = 65536

		require.Error(t, options.Validate())
	})

	t.Run("no handler", func(t *testing.T) {
		options := validOptions()
		options.MessageHandler = nil

		require.Error(t, options.Validate())
	})

	t.Run("nil handler", func(t *testing.T) {
		options := validOptions()
		options.MessageHandler = []chatbotinterfaces.MessageHandler{dummyHandler{}, nil}

		require.Error(t, options.Validate())
	})
}

func TestNewChatBotOptions_GetPort(t *testing.T) {
	t.Run("default port", func(t *testing.T) {
		port, err := (&chatbotutilsoptions.NewChatBotOptions{}).GetPort()
		require.NoError(t, err)
		require.EqualValues(t, chatbotutilsoptions.DefaultPort, port)
	})

	t.Run("configured port", func(t *testing.T) {
		port, err := (&chatbotutilsoptions.NewChatBotOptions{Port: 9000}).GetPort()
		require.NoError(t, err)
		require.EqualValues(t, 9000, port)
	})

	t.Run("invalid port", func(t *testing.T) {
		_, err := (&chatbotutilsoptions.NewChatBotOptions{Port: 70000}).GetPort()
		require.Error(t, err)
	})

	t.Run("nil options", func(t *testing.T) {
		var options *chatbotutilsoptions.NewChatBotOptions

		_, err := options.GetPort()
		require.Error(t, err)
	})
}

func TestNewChatBotOptions_NameAndDescription(t *testing.T) {
	t.Run("defaults", func(t *testing.T) {
		options := &chatbotutilsoptions.NewChatBotOptions{}
		require.EqualValues(t, chatbotutilsoptions.DefaultName, options.GetName())
		require.EqualValues(t, chatbotutilsoptions.DefaultDescription, options.GetDescription())
	})

	t.Run("configured values are stripped", func(t *testing.T) {
		options := &chatbotutilsoptions.NewChatBotOptions{Name: " ping-bot\n", Description: "  My bot. "}
		require.EqualValues(t, "ping-bot", options.GetName())
		require.EqualValues(t, "My bot.", options.GetDescription())
	})

	t.Run("whitespace only values result in the defaults", func(t *testing.T) {
		options := &chatbotutilsoptions.NewChatBotOptions{Name: "  ", Description: "\n"}
		require.EqualValues(t, chatbotutilsoptions.DefaultName, options.GetName())
		require.EqualValues(t, chatbotutilsoptions.DefaultDescription, options.GetDescription())
	})

	t.Run("nil options result in the defaults", func(t *testing.T) {
		var options *chatbotutilsoptions.NewChatBotOptions
		require.EqualValues(t, chatbotutilsoptions.DefaultName, options.GetName())
		require.EqualValues(t, chatbotutilsoptions.DefaultDescription, options.GetDescription())
	})
}

func TestNewChatBotOptions_ZulipApi(t *testing.T) {
	newOptions := func() *chatbotutilsoptions.NewChatBotOptions {
		options := validOptions()
		options.ZulipUrl = "https://chat.example.org"
		options.ZulipApiKey = "api-key"
		options.ZulipToken = "token"

		return options
	}

	t.Run("not configured by default", func(t *testing.T) {
		require.False(t, validOptions().IsZulipApiConfigured())
		require.NoError(t, validOptions().Validate())

		_, err := validOptions().GetZulipUrl()
		require.Error(t, err)
	})

	t.Run("url, api key and token", func(t *testing.T) {
		options := newOptions()
		require.True(t, options.IsZulipApiConfigured())
		require.NoError(t, options.Validate())

		parsed, err := options.GetZulipUrl()
		require.NoError(t, err)
		require.EqualValues(t, "https://chat.example.org", parsed.String())
	})

	t.Run("missing scheme defaults to https", func(t *testing.T) {
		options := newOptions()
		options.ZulipUrl = "chat.example.org"

		parsed, err := options.GetZulipUrl()
		require.NoError(t, err)
		require.EqualValues(t, "https", parsed.Scheme)
	})

	t.Run("url without api key", func(t *testing.T) {
		options := newOptions()
		options.ZulipApiKey = " "

		require.Error(t, options.Validate())
	})

	t.Run("api key without url", func(t *testing.T) {
		options := newOptions()
		options.ZulipUrl = ""

		require.Error(t, options.Validate())
	})

	t.Run("url without token", func(t *testing.T) {
		options := newOptions()
		options.ZulipToken = ""

		require.Error(t, options.Validate())
	})

	t.Run("invalid url", func(t *testing.T) {
		options := newOptions()
		options.ZulipUrl = "http://"

		require.Error(t, options.Validate())
	})
}
