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
// Handlers can optionally implement CommandDescriber to be listed by the help command
// and DeferredHandler if they need a long time to respond.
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

// DeferredResponse is the response of a DeferredHandler.
type DeferredResponse struct {
	// Immediate is sent at once (e.g. "thinking...").
	Immediate string

	// Final returns the final response. It is called after the immediate response
	// was sent. The ctx passed to it is independent of the request.
	// An empty final response is not sent.
	Final func(ctx context.Context) (string, error)
}

// DeferredHandler is optionally implemented by a MessageHandler which needs a long time
// to respond (e.g. waiting for an LLM).
//
// If the message source can receive an answer later (currently Zulip with the Zulip API
// configured) the chatbot sends Immediate at once and delivers the result of Final later.
// In all other cases Handle is used and the caller waits for the response.
type DeferredHandler interface {
	MessageHandler

	// HandleDeferred is called instead of Handle. It is only called if Matches returned true.
	// It must return quickly and must not do the slow work, this is the job of Final.
	// Final must not use the ctx passed to HandleDeferred, since it ends with the request.
	HandleDeferred(ctx context.Context, message string) (*DeferredResponse, error)
}
