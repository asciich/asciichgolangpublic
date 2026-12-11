# chatbotutils

A small stateless chatbot. A single message is processed and a single response is generated.

- The message handlers are defined by the interfaces of [`chatbotinterfaces`](../chatbotinterfaces/README.md). Ready to use handlers are provided by [`chatbotmessagehandler`](../chatbotmessagehandler/README.md).
- The first handler matching the message is executed. If no handler matches, `ErrNoMatchingHandler` is the result.
- The options are defined in [`chatbotutilsoptions`](chatbotutilsoptions/README.md).

## Usage

```golang
package main

import (
    "context"
    "log"
    "os/signal"
    "syscall"

    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotinterfaces"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotmessagehandler"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
)

func main() {
    bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
        Webhook: true,
        Port:    8080,
        Metrics: true,
        MessageHandler: []chatbotinterfaces.MessageHandler{
            chatbotmessagehandler.NewPingHandler(),
            chatbotmessagehandler.NewTimeHandler(nil),
        },
    })
    if err != nil {
        log.Fatal(err)
    }

    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    err = bot.Run(ctx)
    if err != nil {
        log.Fatal(err)
    }
}
```

Send a message using the webhook:

```bash
curl -d 'ping' localhost:8080/api/v1/webhook/process_message
curl -d 'Now' localhost:8080/api/v1/webhook/process_message
```

Show the metrics:

```bash
curl localhost:8080/metrics | grep chatbot_
```

### HTTP status codes of the webhook

| Status | Meaning |
|---|---|
| `200` | The response of the first matching handler |
| `404` | No handler matches the message |
| `405` | Request is not a `POST` |
| `413` | Message larger than 1 MiB |
| `500` | Processing failed (details are logged) |

## Examples

- [Example_NewChatbot_test.go](Example_NewChatbot_test.go)

## Specifications

For specifications see [chatbotutils.spec.md](chatbotutils.spec.md)
