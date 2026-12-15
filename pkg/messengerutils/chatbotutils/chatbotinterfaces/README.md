# chatbotinterfaces

Interfaces used by the chatbot packages:

- `Chatbot`: a chatbot created by [`chatbotutils`](../README.md).
- `MessageHandler`: processes a single message. Reusable handlers are provided by [`chatbotmessagehandler`](../chatbotmessagehandler/README.md).
- `CommandDescriber`: optionally implemented by a `MessageHandler` to describe its commands (`CommandDescription` with `Triggers` and `Description`). The `help` command lists them.
- `DeferredHandler`: optionally implemented by a `MessageHandler` which needs a long time to respond. It returns an immediate response (e.g. `thinking...`) and a function delivering the final response later (currently Zulip with the Zulip API configured).
- `ErrNoMatchingHandler`: returned if no handler matches a message.

## Usage

A handler with an exact match (the message is not normalized by the chatbot) which is listed by the `help` command:

```golang
import (
    "context"

    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
)

type triggerHandler struct{}

var _ chatbotinterfaces.MessageHandler = &triggerHandler{}
var _ chatbotinterfaces.CommandDescriber = &triggerHandler{}

// Exact match: only "TrigGer" matches.
func (t *triggerHandler) Matches(ctx context.Context, message string) (bool, error) {
    return message == "TrigGer", nil
}

func (t *triggerHandler) Handle(ctx context.Context, message string) (string, error) {
    return "triggered", nil
}

// Optional: Makes the handler visible in the help command.
func (t *triggerHandler) Commands() []chatbotinterfaces.CommandDescription {
    return []chatbotinterfaces.CommandDescription{
        {Triggers: []string{"TrigGer"}, Description: "Responds with triggered (exact match)."},
    }
}
```

For a relaxed match use [`chatbotgeneric`](../chatbotgeneric/README.md).

## Specifications

For specifications see [chatbotinterfaces.spec.md](chatbotinterfaces.spec.md)
