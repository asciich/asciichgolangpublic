# chatbotmessagehandler

Reusable message handlers for [`chatbotutils`](../README.md). All handlers implement `MessageHandler` of [`chatbotinterfaces`](../chatbotinterfaces/README.md) and describe their commands (`CommandDescriber`), so they are listed by the `help` command.

All handlers use a **relaxed** match (see `MatchRelaxed` in [`chatbotgeneric`](../chatbotgeneric/README.md)). The message is stripped and compared ignoring case.

| Handler | Matches | Response |
|---|---|---|
| `NewPingHandler()` | `ping` | `pong` |
| `NewTimeHandler(options)` | `time`, `date`, `now` | Current time as RFC 3339 |
| `NewHelpHandler(options)` | `help`, `?` | Name and description of the chatbot and the list of all commands |

A chatbot created by [`chatbotutils`](../README.md) already includes the help handler. It only has to be created manually if the handlers are used without `chatbotutils`.

The options of the handlers are defined in [`chatbotmessagehandleroptions`](chatbotmessagehandleroptions/README.md).

## Usage

```golang
import (
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
)

handlers := []chatbotinterfaces.MessageHandler{
    chatbotmessagehandler.NewPingHandler(),
    chatbotmessagehandler.NewTimeHandler(nil),
}
```

## Examples

- [Example_NewPingHandler_test.go](Example_NewPingHandler_test.go)
- [Example_NewTimeHandler_test.go](Example_NewTimeHandler_test.go)
- [Example_NewHelpHandler_test.go](Example_NewHelpHandler_test.go)

## Specifications

For specifications see [chatbotmessagehandler.spec.md](chatbotmessagehandler.spec.md)
