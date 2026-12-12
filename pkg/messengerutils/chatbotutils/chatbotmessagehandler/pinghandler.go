// Package chatbotmessagehandler provides reusable message handlers.
//
// All handlers in this package use a relaxed match (see chatbotgeneric.MatchRelaxed).
// See chatbotmessagehandler.spec.md for the specification.
package chatbotmessagehandler

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type pingHandler struct{}

var _ chatbotinterfaces.CommandDescriber = &pingHandler{}

// NewPingHandler returns a handler which responds with "pong" to "ping".
//
// Match strictness: relaxed. The message is stripped and compared ignoring case.
func NewPingHandler() chatbotinterfaces.MessageHandler {
	return &pingHandler{}
}

func (p *pingHandler) Matches(ctx context.Context, message string) (bool, error) {
	ret := chatbotgeneric.MatchRelaxed(message, "ping")

	return ret, nil
}

func (p *pingHandler) Commands() []chatbotinterfaces.CommandDescription {
	return []chatbotinterfaces.CommandDescription{
		{
			Triggers:    []string{"ping"},
			Description: "Responds with pong.",
		},
	}
}

// Handle must only be called after Matches returned true. Otherwise an error
// wrapping chatbotinterfaces.ErrNoMatchingHandler is returned.
func (p *pingHandler) Handle(ctx context.Context, message string) (string, error) {
	matches, err := p.Matches(ctx, message)
	if err != nil {
		return "", err
	}

	if !matches {
		return "", tracederrors.TracedErrorf("%w: ping handler does not match '%s'.", chatbotinterfaces.ErrNoMatchingHandler, message)
	}

	ret := "pong"

	return ret, nil
}
