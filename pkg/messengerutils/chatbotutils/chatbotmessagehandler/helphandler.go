package chatbotmessagehandler

import (
	"context"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type helpHandler struct {
	name        string
	description string
	handlers    []chatbotinterfaces.MessageHandler
}

var _ chatbotinterfaces.CommandDescriber = &helpHandler{}

// NewHelpHandler returns a handler which responds to "help" or "?" with the name
// and the description of the chatbot followed by a list of all known commands.
//
// The commands of the handlers in options.MessageHandler are listed if they implement
// chatbotinterfaces.CommandDescriber. The command of the help handler itself is listed first.
//
// Match strictness: relaxed. The message is stripped and compared ignoring case.
//
// options may be nil, in which case all defaults are used.
func NewHelpHandler(options *chatbotmessagehandleroptions.NewHelpHandlerOptions) chatbotinterfaces.MessageHandler {
	return &helpHandler{
		name:        options.GetName(),
		description: options.GetDescription(),
		handlers:    options.GetMessageHandler(),
	}
}

func (h *helpHandler) Matches(ctx context.Context, message string) (bool, error) {
	ret := chatbotgeneric.MatchRelaxed(message, "help", "?")

	return ret, nil
}

func (h *helpHandler) Commands() []chatbotinterfaces.CommandDescription {
	return []chatbotinterfaces.CommandDescription{
		{
			Triggers:    []string{"help", "?"},
			Description: "Shows the name and description of the chatbot and the list of all commands.",
		},
	}
}

// listCommands returns the commands of the help handler followed by the commands
// of all handlers implementing chatbotinterfaces.CommandDescriber.
func (h *helpHandler) listCommands() []chatbotinterfaces.CommandDescription {
	ret := h.Commands()

	for _, handler := range h.handlers {
		describer, ok := handler.(chatbotinterfaces.CommandDescriber)
		if !ok {
			continue
		}

		for _, command := range describer.Commands() {
			if len(command.Triggers) == 0 {
				continue
			}

			ret = append(ret, command)
		}
	}

	return ret
}

// Handle must only be called after Matches returned true. Otherwise an error
// wrapping chatbotinterfaces.ErrNoMatchingHandler is returned.
//
// The response is plain text which is valid Markdown as well.
func (h *helpHandler) Handle(ctx context.Context, message string) (string, error) {
	matches, err := h.Matches(ctx, message)
	if err != nil {
		return "", err
	}

	if !matches {
		return "", tracederrors.TracedErrorf("%w: help handler does not match '%s'.", chatbotinterfaces.ErrNoMatchingHandler, message)
	}

	var sb strings.Builder

	sb.WriteString(h.name)
	sb.WriteString("\n")

	if h.description != "" {
		sb.WriteString("\n")
		sb.WriteString(h.description)
		sb.WriteString("\n")
	}

	sb.WriteString("\nCommands:\n\n")

	for _, command := range h.listCommands() {
		sb.WriteString("- ")
		sb.WriteString(strings.Join(command.Triggers, ", "))

		if command.Description != "" {
			sb.WriteString(": ")
			sb.WriteString(command.Description)
		}

		sb.WriteString("\n")
	}

	ret := strings.TrimSuffix(sb.String(), "\n")

	return ret, nil
}
