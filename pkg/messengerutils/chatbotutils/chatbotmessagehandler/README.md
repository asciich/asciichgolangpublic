# chatbotmessagehandler

Reusable message handlers for [`chatbotutils`](../README.md). All handlers implement `MessageHandler` of [`chatbotinterfaces`](../chatbotinterfaces/README.md) and describe their commands (`CommandDescriber`), so they are listed by the `help` command.

All handlers except the catch-all handler `NewOllamaPromptHandler` use a **relaxed** match (see `MatchRelaxed` in [`chatbotgeneric`](../chatbotgeneric/README.md)). The message is stripped and compared ignoring case.

| Handler | Matches | Response |
|---|---|---|
| `NewPingHandler()` | `ping` | `pong` |
| `NewTimeHandler(options)` | `time`, `date`, `now` | Current time as RFC 3339 |
| `NewHelpHandler(options)` | `help`, `?` | Name and description of the chatbot and the list of all commands |
| `NewOllamaPromptHandler(options)` | Every message except blank ones (catch-all) | The response of the LLM running on ollama |

A chatbot created by [`chatbotutils`](../README.md) already includes the help handler. It only has to be created manually if the handlers are used without `chatbotutils`.

The ollama prompt handler matches nearly everything, so it **must be the last handler** in the list. It returns an error at creation if the base URL is missing.

The ollama prompt handler also implements `DeferredHandler`. If the chatbot can post answers later (Zulip with the Zulip API) the immediate response is `thinking...` and the response of the LLM follows as a new message.

The options of the handlers are defined in [`chatbotmessagehandleroptions`](chatbotmessagehandleroptions/README.md).

## Usage

```golang
import (
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
)

ollamaHandler, err := chatbotmessagehandler.NewOllamaPromptHandler(&chatbotmessagehandleroptions.NewOllamaPromptHandlerOptions{
    BaseUrl:   "http://localhost:11434",
    ModelName: "TinyLlama",
})
if err != nil {
    return err
}

handlers := []chatbotinterfaces.MessageHandler{
    chatbotmessagehandler.NewPingHandler(),
    chatbotmessagehandler.NewTimeHandler(nil),
    ollamaHandler, // Catch-all: always the last one.
}
```

## Examples

- [Example_NewPingHandler_test.go](Example_NewPingHandler_test.go)
- [Example_NewTimeHandler_test.go](Example_NewTimeHandler_test.go)
- [Example_NewHelpHandler_test.go](Example_NewHelpHandler_test.go)
- [Example_NewOllamaPromptHandler_test.go](Example_NewOllamaPromptHandler_test.go)

## Specifications

For specifications see [chatbotmessagehandler.spec.md](chatbotmessagehandler.spec.md)
