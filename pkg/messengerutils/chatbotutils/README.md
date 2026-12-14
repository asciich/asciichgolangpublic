# chatbotutils

A small stateless chatbot. A single message is processed and a single response is generated.

- The message handlers are defined by the interfaces of [`chatbotinterfaces`](chatbotinterfaces/README.md). Ready to use handlers are provided by [`chatbotmessagehandler`](chatbotmessagehandler/README.md). Small helpers like the relaxed match are provided by [`chatbotgeneric`](chatbotgeneric/README.md).
- The first handler matching the message is executed. If no handler matches, `ErrNoMatchingHandler` is the result.
- The messages `help` and `?` are always answered with the name, the description and the list of all commands of the chatbot (see [Help](#help)).
- The options are defined in [`chatbotutilsoptions`](chatbotutilsoptions/README.md).

## Usage

```golang
package main

import (
    "context"
    "log"
    "os/signal"
    "syscall"

    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
    "github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
)

func main() {
    bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
        Name:        "my-bot",
        Description: "My first bot.",
        Webhook:     true,
        Port:        8080,
        Metrics:     true,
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
curl -d 'help' localhost:8080/api/v1/webhook/process_message
```

Show the metrics:

```bash
curl localhost:8080/metrics | grep chatbot_
```

### Endpoints

| Endpoint | Method | Description |
|---|---|---|
| `/api/v1/webhook/process_message` | `POST` | Process a message. The body is the plain text message or a Zulip outgoing webhook payload. |
| `/metrics` | `GET` | Prometheus metrics. Only if `Metrics` is enabled. |
| `/healthz` | `GET`, `HEAD` | Liveness: `200` `ok` as long as the webserver answers. |
| `/readyz` | `GET`, `HEAD` | Readiness: `200` `ok` while serving, `503` `not ready` as soon as the shutdown begins. |

The health endpoints are not counted in the metrics.

Kubernetes probes:

```yaml
livenessProbe:
  httpGet:
    path: /healthz
    port: 8080
readinessProbe:
  httpGet:
    path: /readyz
    port: 8080
```

### HTTP status codes of the webhook

| Status | Meaning |
|---|---|
| `200` | The response of the first matching handler |
| `400` | Zulip request with an invalid payload (not valid JSON or no `bot_email`) |
| `401` | Zulip request with a wrong or missing token. Only if `ZulipToken` is set. |
| `404` | No handler matches the message |
| `405` | Request is not a `POST` |
| `413` | Message larger than 1 MiB |
| `500` | Processing failed (details are logged) |

### Help

The messages `help` and `?` return the name and the description of the chatbot followed by all known commands:

```bash
curl -d 'help' localhost:8080/api/v1/webhook/process_message
```

```text
my-bot

My first bot.

Commands:

- help, ?: Shows the name and description of the chatbot and the list of all commands.
- ping: Responds with pong.
- time, date, now: Responds with the current time (RFC 3339).
```

- Set `Name` and `Description` in the options to change the first lines. Defaults are `chatbot` and `A simple stateless chatbot.`.
- The help handler is added automatically in front of the configured handlers, so a custom handler can not shadow it.
- A custom handler is listed if it implements `CommandDescriber` of [`chatbotinterfaces`](chatbotinterfaces/README.md). Otherwise it works but isn't listed.
- The response is valid Markdown, so Zulip shows the commands as list.

### Zulip

The webhook can be used as *Outgoing webhook* bot of [Zulip](https://zulip.com). Create a bot of the type "Outgoing webhook" and use the webhook URL as endpoint:

```
http://<host>:8080/api/v1/webhook/process_message
```

- Requests with the mime type `application/json` are handled as Zulip payload. The text of the message (`data`) is passed to the message handlers.
- The response is returned as `{"content": "..."}` and posted by Zulip as reply of the bot. An empty response results in `{"response_not_required": true}`.
- Set `ZulipToken` in the options to only accept requests with the token of the bot. The token is shown in the bot settings of Zulip.
- Plain text requests (like `curl -d ping`) keep working on the same endpoint.
- The raw Zulip payload is never logged since it contains the token.

```bash
curl -H 'Content-Type: application/json' \
  -d '{"data": "ping", "bot_email": "bot@example.org", "token": "secret", "trigger": "direct_message", "message": {}}' \
  localhost:8080/api/v1/webhook/process_message
# {"content":"pong"}
```

#### Slow answers (e.g. LLM)

Zulip only waits a few seconds for the answer of an outgoing webhook. Slow handlers like the ollama prompt handler therefore answer `thinking...` at once and the bot posts the result later as a new message using the Zulip API.

Required:

- A Zulip bot of the type **Outgoing webhook**, the same type as for the normal webhook. Find the API key in *Personal settings → Bots → Active bots*.
- `ZulipUrl` and `ZulipApiKey` in the options. `ZulipToken` is required as well, since the bot posts using its API key.

```bash
export CHATBOT_ZULIP_URL=https://chat.example.org
export CHATBOT_ZULIP_TOKEN=<token of the bot>
export CHATBOT_ZULIP_API_KEY=<API key of the bot>
asciichgolangpublic messenger chatbot run-ollama-prompt --model TinyLlama
```

- The answer is posted to the same stream and topic or the same direct message recipients.
- Answers longer than 9000 characters are split into several messages.
- If the LLM request fails the chat gets `Sorry, processing your message failed.`. The details are logged.
- Plain text requests (like `curl`) always wait for the full response.

### Logging

If verbose is enabled the processing of every message is logged:

- A started message, one message per checked message handler and a finished message. The content of the message is not part of this log, only its size.
- If no message handler took the request, the method, path, mime type and the received message are logged for debugging. The message is escaped and truncated to 1024 bytes.

## CLI

Three ready to use chatbots are available as CLI commands:

| Command | Handlers |
|---|---|
| `run-example` | `ping`, `time` and `help` |
| `run-ping` | `ping` and `help` |
| `run-ollama-prompt` | `ping`, `time`, `help` and every other message is sent as prompt to ollama |

```bash
asciichgolangpublic messenger chatbot run-example --port 8080 --metrics
asciichgolangpublic messenger chatbot run-ping --port 8080
asciichgolangpublic messenger chatbot run-ollama-prompt --model TinyLlama --host ollama.example.com:12345
```

All commands have the same flags:

- `--port`: Port of the webhook webserver. Default is `8080`.
- `--metrics`: Additionally expose the `/metrics` endpoint.
- `--zulip-token`: Token of the Zulip bot. Only Zulip requests with this token are accepted. If not set the environment variable `CHATBOT_ZULIP_TOKEN` is used. Prefer the environment variable, since arguments are visible in the process list.
- `--zulip-url`: URL of the Zulip server. If not set the environment variable `CHATBOT_ZULIP_URL` is used.
- `--zulip-api-key`: API key of the Zulip bot to post slow answers later. If not set the environment variable `CHATBOT_ZULIP_API_KEY` is used. Prefer the environment variable.

`run-ollama-prompt` additionally has:

- `--host`: Host of the ollama server, e.g. `localhost:11434`. Missing scheme defaults to `http`, missing hostname to `localhost` and missing port to the default ollama port. Can also be read from the `OPENAI_BASE_URL` environment variable.
- `--model`: Name of the LLM model to use.

If the environment variable `OPENAI_API_KEY` is set it is sent as `Authorization: Bearer` header.

The chatbot stops gracefully on `SIGINT` (`Ctrl+C`) and `SIGTERM`.

## Examples

- [Example_NewChatbot_test.go](Example_NewChatbot_test.go)

## Specifications

For specifications see [chatbotutils.spec.md](chatbotutils.spec.md)
