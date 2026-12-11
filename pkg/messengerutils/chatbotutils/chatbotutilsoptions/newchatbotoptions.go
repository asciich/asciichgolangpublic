// Package chatbotutilsoptions contains the options of chatbotutils.
//
// See chatbotutils.spec.md for the specification.
package chatbotutilsoptions

import (
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// DefaultPort is the port used if NewChatBotOptions.Port is not set.
const DefaultPort = 8080

// NewChatBotOptions are the options for chatbotutils.NewChatbot.
type NewChatBotOptions struct {
	// Webhook enables the webhook. If true a webserver providing
	// /api/v1/webhook/process_message is started. Default is false.
	Webhook bool

	// Port is the port the webserver listens on. 0 means not set and results
	// in DefaultPort. Only used if Webhook is true.
	Port int

	// Metrics additionally exposes the /metrics endpoint on the same webserver.
	// Requires Webhook. Default is false.
	Metrics bool

	// MessageHandler is the list of message handlers. The first matching
	// handler is executed. Required, at least one handler.
	MessageHandler []chatbotinterfaces.MessageHandler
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

	return nil
}
