# chatbotmessagehandler

Reusable message handlers for [`chatbotutils`](../chatbotutils/README.md). All handlers implement `MessageHandler` of [`chatbotinterfaces`](../chatbotinterfaces/README.md).

All handlers use a **relaxed** match (see `MatchRelaxed` in [`chatbotgeneric`](../chatbotgeneric/README.md)). The message is stripped and compared ignoring case.

| Handler | Matches | Response |
|---|---|---|
| `NewPingHandler()` | `ping` | `pong` |
| `NewTimeHandler(options)` | `time`, `date`, `now` | Current time as RFC 3339 |

The options of the handlers are defined in [`chatbotmessagehandleroptions`](chatbotmessagehandleroptions/README.md).

## Usage

```golang
import (
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotinterfaces"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotmessagehandler"
)

handlers := []chatbotinterfaces.MessageHandler{
    chatbotmessagehandler.NewPingHandler(),
    chatbotmessagehandler.NewTimeHandler(nil),
}
```

## Examples

- [Example_NewPingHandler_test.go](Example_NewPingHandler_test.go)
- [Example_NewTimeHandler_test.go](Example_NewTimeHandler_test.go)

## Specifications

For specifications see [chatbotmessagehandler.spec.md](chatbotmessagehandler.spec.md)
