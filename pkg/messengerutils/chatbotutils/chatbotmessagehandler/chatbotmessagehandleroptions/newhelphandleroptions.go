package chatbotmessagehandleroptions

import (
	"slices"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
)

// DefaultHelpName is the chatbot name used by the help handler if no name is set.
const DefaultHelpName = "chatbot"

// NewHelpHandlerOptions are the options for chatbotmessagehandler.NewHelpHandler.
// All fields are optional. The getters are safe to call on a nil receiver.
type NewHelpHandlerOptions struct {
	// Name is the name of the chatbot. Default is DefaultHelpName.
	Name string

	// Description is the description of the chatbot. Default is empty (not shown).
	Description string

	// MessageHandler are the handlers whose commands are listed.
	// Only handlers implementing chatbotinterfaces.CommandDescriber are listed.
	MessageHandler []chatbotinterfaces.MessageHandler
}

// GetName returns the stripped name or DefaultHelpName if no name is set.
func (n *NewHelpHandlerOptions) GetName() string {
	if n == nil {
		return DefaultHelpName
	}

	ret := strings.TrimSpace(n.Name)
	if ret == "" {
		return DefaultHelpName
	}

	return ret
}

// GetDescription returns the stripped description. It is empty if none is set.
func (n *NewHelpHandlerOptions) GetDescription() string {
	if n == nil {
		return ""
	}

	ret := strings.TrimSpace(n.Description)

	return ret
}

// GetMessageHandler returns a copy of the handlers to list.
func (n *NewHelpHandlerOptions) GetMessageHandler() []chatbotinterfaces.MessageHandler {
	if n == nil {
		return nil
	}

	ret := slices.Clone(n.MessageHandler)

	return ret
}
