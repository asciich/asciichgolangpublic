// Package chatbotinterfaces contains the interfaces used by the chatbot packages.
//
// See chatbotinterfaces.spec.md for the specification.
package chatbotinterfaces

import (
	"context"
	"errors"
)

// ErrNoMatchingHandler is returned if no message handler is responsible for a message.
var ErrNoMatchingHandler = errors.New("no matching message handler")

// Chatbot is a chatbot as created by chatbotutils.NewChatbot.
type Chatbot interface {
	// Run runs the chatbot and blocks until ctx is cancelled or an error occurs.
	// It returns nil if the chatbot was stopped by cancelling ctx.
	Run(ctx context.Context) error
}

// MessageHandler processes a single message and returns a single response (stateless).
//
// Every implementation must document how specific or open its match is
// (e.g. exact or relaxed). The message is passed unmodified (raw) by the chatbot.
//
// Handlers can optionally implement CommandDescriber to be listed by the help command.
type MessageHandler interface {
	// Matches returns true if the handler is responsible for the given message.
	// It must be cheap and must not have side effects.
	Matches(ctx context.Context, message string) (bool, error)

	// Handle processes the message and returns the response text.
	// It is only called if Matches returned true.
	Handle(ctx context.Context, message string) (string, error)
}

// CommandDescription describes a command a MessageHandler responds to.
type CommandDescription struct {
	// Triggers are the messages triggering the command (e.g. "time", "date", "now").
	Triggers []string

	// Description is a short description of what the command does.
	Description string
}

// CommandDescriber is optionally implemented by a MessageHandler to describe its commands.
//
// The help command lists the commands of all handlers implementing it.
// Handlers not implementing it still work but are not listed.
type CommandDescriber interface {
	// Commands returns the commands the handler responds to.
	Commands() []CommandDescription
}
