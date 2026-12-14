// Package chatbotutilsoptions contains the options of chatbotutils.
//
// See chatbotutils.spec.md for the specification.
package chatbotutilsoptions

import (
	"context"
	"net/url"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

const (
	// DefaultPort is the port used if NewChatBotOptions.Port is not set.
	DefaultPort = 8080

	// DefaultName is the name of the chatbot used if NewChatBotOptions.Name is not set.
	DefaultName = "chatbot"

	// DefaultDescription is the description of the chatbot used if NewChatBotOptions.Description is not set.
	DefaultDescription = "A simple stateless chatbot."
)

// NewChatBotOptions are the options for chatbotutils.NewChatbot.
type NewChatBotOptions struct {
	// Name is the name of the chatbot shown by the help command. Default is DefaultName.
	Name string

	// Description is the description of the chatbot shown by the help command.
	// Default is DefaultDescription.
	Description string

	// Webhook enables the webhook. If true a webserver providing
	// /api/v1/webhook/process_message is started. Default is false.
	Webhook bool

	// Port is the port the webserver listens on. 0 means not set and results
	// in DefaultPort. Only used if Webhook is true.
	Port int

	// Metrics additionally exposes the /metrics endpoint on the same webserver.
	// Requires Webhook. Default is false.
	Metrics bool

	// ZulipToken is the token of the Zulip outgoing webhook bot. If set, Zulip
	// requests must contain the same token, otherwise they are rejected.
	// If empty the token is not checked. Plain text requests are not affected.
	// Required if ZulipUrl is set.
	ZulipToken string

	// ZulipUrl is the URL of the Zulip server (e.g. https://chat.example.org).
	// Together with ZulipApiKey it enables deferred responses: Slow handlers (see
	// chatbotinterfaces.DeferredHandler) answer at once and the result is posted later
	// using the Zulip API. A missing scheme defaults to https.
	// Requires ZulipApiKey and ZulipToken.
	ZulipUrl string

	// ZulipApiKey is the API key of the Zulip outgoing webhook bot used to post the
	// deferred responses. Requires ZulipUrl.
	ZulipApiKey string

	// MessageHandler is the list of message handlers. The first matching
	// handler is executed. Required, at least one handler.
	// A help handler is added automatically in front of them.
	MessageHandler []chatbotinterfaces.MessageHandler
}

// GetName returns the stripped name or DefaultName if no name is set.
func (n *NewChatBotOptions) GetName() string {
	if n == nil {
		return DefaultName
	}

	ret := strings.TrimSpace(n.Name)
	if ret == "" {
		return DefaultName
	}

	return ret
}

// GetDescription returns the stripped description or DefaultDescription if no description is set.
func (n *NewChatBotOptions) GetDescription() string {
	if n == nil {
		return DefaultDescription
	}

	ret := strings.TrimSpace(n.Description)
	if ret == "" {
		return DefaultDescription
	}

	return ret
}

// GetPort returns the configured port or DefaultPort if Port is 0.
// It returns an error if the port is not between 1 and 65535.
func (n *NewChatBotOptions) GetPort() (int, error) {
	if n == nil {
		return 0, tracederrors.TracedErrorNil("options")
	}

	if n.Port == 0 {
		return DefaultPort, nil
	}

	if n.Port < 1 || n.Port > 65535 {
		return 0, tracederrors.TracedErrorf("Invalid port '%d': The port must be between 1 and 65535.", n.Port)
	}

	return n.Port, nil
}

// IsZulipApiConfigured returns true if ZulipUrl is set, which means deferred
// responses are sent using the Zulip API.
func (n *NewChatBotOptions) IsZulipApiConfigured() bool {
	if n == nil {
		return false
	}

	return strings.TrimSpace(n.ZulipUrl) != ""
}

// GetZulipUrl returns the parsed URL of the Zulip server. A missing scheme defaults to https.
// It returns an error if ZulipUrl is not set or invalid.
func (n *NewChatBotOptions) GetZulipUrl() (*url.URL, error) {
	if n == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	raw := strings.TrimSpace(n.ZulipUrl)
	if raw == "" {
		return nil, tracederrors.TracedErrorEmptyString("ZulipUrl")
	}

	ret, err := urlsutils.ParseUrl(context.Background(), raw, &urlsoptions.ParseOptions{DefaultScheme: "https"})
	if err != nil {
		return nil, err
	}

	return ret, nil
}

// Validate checks the options and returns an error for invalid values or
// invalid combinations.
func (n *NewChatBotOptions) Validate() error {
	if n == nil {
		return tracederrors.TracedErrorNil("options")
	}

	if n.Metrics && !n.Webhook {
		return tracederrors.TracedError("Metrics require the webhook: Metrics is true but Webhook is false.")
	}

	if !n.Webhook {
		return tracederrors.TracedError("No input channel enabled: Webhook must be true.")
	}

	_, err := n.GetPort()
	if err != nil {
		return err
	}

	if len(n.MessageHandler) == 0 {
		return tracederrors.TracedError("MessageHandler must contain at least one handler.")
	}

	for i, handler := range n.MessageHandler {
		if handler == nil {
			return tracederrors.TracedErrorf("MessageHandler[%d] must not be nil.", i)
		}
	}

	apiKeySet := strings.TrimSpace(n.ZulipApiKey) != ""
	if n.IsZulipApiConfigured() || apiKeySet {
		if !n.IsZulipApiConfigured() {
			return tracederrors.TracedError("ZulipApiKey is set but ZulipUrl is missing.")
		}

		if !apiKeySet {
			return tracederrors.TracedError("ZulipUrl is set but ZulipApiKey is missing.")
		}

		if n.ZulipToken == "" {
			return tracederrors.TracedError("ZulipToken is required if ZulipUrl is set. Without the token everybody reaching the webhook could make the bot post messages using its API key.")
		}

		_, err = n.GetZulipUrl()
		if err != nil {
			return err
		}
	}

	return nil
}
