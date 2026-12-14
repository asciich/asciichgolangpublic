package chatbotmessagehandler

import (
	"context"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type timeHandler struct {
	location *time.Location
	now      func() time.Time
}

var _ chatbotinterfaces.CommandDescriber = &timeHandler{}

// NewTimeHandler returns a handler which responds with the current time
// (RFC 3339) to "time", "date" or "now".
//
// Match strictness: relaxed. The message is stripped and compared ignoring case.
//
// options may be nil, in which case all defaults are used.
func NewTimeHandler(options *chatbotmessagehandleroptions.NewTimeHandlerOptions) chatbotinterfaces.MessageHandler {
	return &timeHandler{
		location: options.GetLocation(),
		now:      options.GetNow(),
	}
}

func (t *timeHandler) Matches(ctx context.Context, message string) (bool, error) {
	ret := chatbotgeneric.MatchRelaxed(message, "time", "date", "now")

	return ret, nil
}

func (t *timeHandler) Commands() []chatbotinterfaces.CommandDescription {
	return []chatbotinterfaces.CommandDescription{
		{
			Triggers:    []string{"time", "date", "now"},
			Description: "Responds with the current time (RFC 3339).",
		},
	}
}

// Handle must only be called after Matches returned true. Otherwise an error
// wrapping chatbotinterfaces.ErrNoMatchingHandler is returned.
func (t *timeHandler) Handle(ctx context.Context, message string) (string, error) {
	matches, err := t.Matches(ctx, message)
	if err != nil {
		return "", err
	}

	if !matches {
		return "", tracederrors.TracedErrorf("%w: time handler does not match '%s'.", chatbotinterfaces.ErrNoMatchingHandler, message)
	}

	ret := t.now().In(t.location).Format(time.RFC3339)

	return ret, nil
}
