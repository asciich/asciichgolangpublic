# chatbotinterfaces

Interfaces used by the chatbot packages:

- `Chatbot`: a chatbot created by [`chatbotutils`](../chatbotutils/README.md).
- `MessageHandler`: processes a single message. Reusable handlers are provided by [`chatbotmessagehandler`](../chatbotmessagehandler/README.md).
- `ErrNoMatchingHandler`: returned if no handler matches a message.

## Usage

A handler with an exact match (the message is not normalized by the chatbot):

```golang
import (
    "context"

    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotinterfaces"
)

type triggerHandler struct{}

var _ chatbotinterfaces.MessageHandler = &triggerHandler{}

// Exact match: only "TrigGer" matches.
func (t *triggerHandler) Matches(ctx context.Context, message string) (bool, error) {
    return message == "TrigGer", nil
}

func (t *triggerHandler) Handle(ctx context.Context, message string) (string, error) {
    return "triggered", nil
}
```

For a relaxed match use [`chatbotgeneric`](../chatbotgeneric/README.md).

## Specifications

For specifications see [chatbotinterfaces.spec.md](chatbotinterfaces.spec.md)
