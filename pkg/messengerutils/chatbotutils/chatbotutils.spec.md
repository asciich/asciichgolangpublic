# chatbotutils specifications

These are the specifications for the [`chatbotutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## General rules

- Processing a message means processing a single message and generate a response. This approach is stateless, one of the simplest examples is a `ping` message which is returned by `pong`.
- Processing a conversation means to process multiple follow up messages as a conversation. This is currently not in focus and might be implemented later.
- The message is passed unmodified (raw) to the message handlers. How specific or open a match is, is defined by each handler (see [`chatbotinterfaces`](chatbotinterfaces/README.md)).

## Implementation

- With `NewChatbot(options *chatbotutilsoptions.NewChatBotOptions) (chatbotinterfaces.Chatbot, error)` a new bot is generated. It returns an error if the options are invalid (see [Options](#options)), so an invalid configuration fails at startup and not at the first request. The created chatbot object provides a `Run(ctx context.Context) error` function to actually run the chatbot.
- If `Webhook: true` in `NewChatBotOptions` is set the chatbot starts a webserver on the specified `Port` providing `/api/v1/webhook/process_message`. The message can be sent as plain text using Post and the returned text will be the response.
    - The response is plain text with status `200`.
    - If no handler matches (`chatbotinterfaces.ErrNoMatchingHandler`) the status is `404` and the body is `no matching message handler`.
    - Any other processing error results in `500` and the body `internal server error`. The details are logged and not sent to the client.
    - Requests which are not `POST` result in `405`.
    - The request body is limited to 1 MiB. Larger requests result in `413`.
- The webhook additionally supports the Zulip outgoing webhook (bot type "Outgoing webhook"):
    - A request with the mime type `application/json` (parameters like `charset` are ignored) is handled as Zulip payload. All other requests are handled as plain text.
    - The field `data` of the payload (the message text without the mention of the bot) is passed as message to the message handlers. The handlers do not know about Zulip.
    - A payload which is not valid JSON or has no `bot_email` results in `400`.
    - If `ZulipToken` is set, the `token` of the payload must be the same (compared in constant time). Otherwise the status is `401`. If `ZulipToken` is empty the token is not checked. Plain text requests are not affected.
    - The response of the first matching handler is returned with status `200` as JSON `{"content": "<response>"}`, which Zulip posts as reply of the bot. An empty response results in `{"response_not_required": true}`.
    - Slow handlers can answer later. A handler implementing `DeferredHandler` of [`chatbotinterfaces`](chatbotinterfaces/README.md) (e.g. the ollama prompt handler) returns an immediate response, e.g. `thinking...`, and a function returning the final response:
        - This is only used for Zulip requests and only if `ZulipUrl` and `ZulipApiKey` are set. In all other cases (plain text, Zulip without the API, a payload without a usable reply target) `Handle` is used and the caller waits for the response.
        - The immediate response is returned at once as `{"content": "<immediate response>"}`. The final response is awaited in the background (at most 5 minutes) and posted as a new message using `POST /api/v1/messages` of the Zulip API. The bot email of the payload and `ZulipApiKey` are used as basic auth.
        - The reply goes to the same stream and topic or to the same recipients of the direct message.
        - Responses longer than 9000 characters are split into several messages.
        - If the final response fails the fixed text `Sorry, processing your message failed.` is posted. The details are only logged. An empty final response is not posted.
        - On shutdown running deferred responses get 5 seconds to finish. After this they are cancelled.
        - The bot type "Outgoing webhook" is required. Its API key is used to post the final response.
        - A deferred request is counted in the metrics when the immediate response is returned.
    - All other errors use the same status codes and plain text bodies as for plain text requests (e.g. `404` if no handler matches).
    - The raw payload is never logged, since it contains the token. If no message handler took the request, the sender, the trigger and the extracted message are logged instead.
- If `Metrics: true` in `NewChatBotOptions` is set additionally the `/metrics` endpoint is exposed in the Prometheus format providing metrics:
    - How many request per second: The counter `chatbot_requests_total` (label `status` with the HTTP status code) counts all requests to the webhook. The rate per second is calculated by Prometheus, e.g. `rate(chatbot_requests_total[1m])`.
    - Request Duration percentile: The summary `chatbot_request_duration_seconds` provides the quantiles `0.5`, `0.9` and `0.99`.
- The `MessageHandler: []chatbotinterfaces.MessageHandler` option can be used to define all message handlers the chatbot should use. The first matching handler in the list is executed. If no handler matches the result is `chatbotinterfaces.ErrNoMatchingHandler`.
- The chatbot always answers the messages `help` and `?` (relaxed match, see `NewHelpHandler` of [`chatbotmessagehandler`](chatbotmessagehandler/README.md)):
    - The response contains the name and the description of the chatbot followed by a list of all known commands and their description.
    - The help handler is added automatically in front of the configured `MessageHandler` list. A configured handler can therefore not shadow it.
    - Only handlers implementing `CommandDescriber` of [`chatbotinterfaces`](chatbotinterfaces/README.md) are listed. Other handlers still work.
- Whenever a webserver is provided implement the `/healthz` and `/readyz` endpoints.
    - They are available whenever the webserver runs, independent of `Metrics`.
    - `/healthz` is the liveness endpoint. It responds with `200` and the body `ok` as long as the webserver answers.
    - `/readyz` is the readiness endpoint. It responds with `200` and the body `ok` once `Run` is serving. As soon as the shutdown begins it responds with `503` and the body `not ready`.
    - Only `GET` and `HEAD` are allowed. Other methods result in `405`.
    - Requests to these endpoints are not counted in the metrics.
- `Run` logs a started and a finished message. It stops gracefully when its context is cancelled and returns `nil` in this case. Requests which are still running are given 5 seconds to finish.
- The processing of a message is logged using `logging.LogInfoByCtxf` (visible if verbose is enabled):
    - A started message, one message per checked message handler (identified by its type) and a finished message. The help handler is counted and logged like every other handler.
    - The content of the message is not part of this log, only its size.
- If no message handler took the request (`no matching message handler` is returned) the request is logged for debugging purposes:
    - HTTP method, path, mime type (`Content-Type` of the request), the source (plain text or Zulip with sender and trigger) and the message passed to the handlers.
    - Mime type and message are logged escaped, so they can not forge log lines.
    - The message is truncated to the first 1024 bytes. The log message contains the full size of the message and whether it was truncated.
- Reusable message handlers like `ping`, `time`, `help` and `ollama-prompt` are provided by [`chatbotmessagehandler`](chatbotmessagehandler/README.md).

## Options

The options are defined in the sub package [`chatbotutilsoptions`](chatbotutilsoptions/README.md).

- Options are passed as a pointer. All fields are optional unless stated otherwise.
- Invalid combinations of options are not silently ignored. They are reported as an error by `NewChatbot`.
- `NewChatBotOptions` has the following fields:
    - `Name string` is the name of the chatbot shown by the `help` command. Default is `chatbot`.
    - `Description string` is the description of the chatbot shown by the `help` command. Default is `A simple stateless chatbot.`.
    - `Webhook bool` enables the webhook. If `true` the chatbot starts a webserver providing `/api/v1/webhook/process_message`. Default is `false`.
    - `Port int` is the port the webserver listens on. `0` means not set and results in the default `8080`. It is only used if `Webhook` is `true`.
    - `Metrics bool` additionally exposes the `/metrics` endpoint on the same webserver. Default is `false`.
    - `ZulipToken string` is the token of the Zulip outgoing webhook bot. If set, Zulip requests must contain the same token. Default is empty (the token is not checked).
    - `ZulipUrl string` is the URL of the Zulip server (e.g. `https://chat.example.org`, parsed with [`urlsutils`](../../urlsutils/README.md), a missing scheme defaults to `https`). Together with `ZulipApiKey` it enables the deferred responses. Default is empty (deferred responses disabled).
    - `ZulipApiKey string` is the API key of the Zulip outgoing webhook bot used to post the deferred responses.
    - `MessageHandler []chatbotinterfaces.MessageHandler` is the list of message handlers. The first matching handler is executed. It is required and must contain at least one handler. The help handler is added automatically in front of them.
- `GetName() string` and `GetDescription() string` return the stripped configured value or the default if it is empty. They can be called on a `nil` receiver.
- `GetPort() (int, error)` returns the configured port or the default `8080` if `Port` is `0`. It returns an error if the port is not between `1` and `65535`.
- `IsZulipApiConfigured() bool` returns `true` if `ZulipUrl` is set. `GetZulipUrl() (*url.URL, error)` returns the parsed URL of the Zulip server and an error if it is not set or invalid.
- `Validate() error` checks the options:
    - `Metrics: true` requires `Webhook: true`, since the metrics are served by the webserver of the webhook.
    - `Port` must be `0` (default) or between `1` and `65535`.
    - `MessageHandler` must not be empty and must not contain a `nil` handler.
    - At least one input channel must be enabled. Currently the webhook is the only one, so `Webhook: true` is required.
    - `ZulipUrl` and `ZulipApiKey` must be set together and `ZulipUrl` must be a valid URL.
    - If `ZulipUrl` is set `ZulipToken` is required. Without the token everybody reaching the webhook could make the bot post messages using its API key.
    - The options themselves must not be `nil`.
- Example usage:
    - `&chatbotutilsoptions.NewChatBotOptions{Name: "my-bot", Description: "My first bot.", Webhook: true, Port: 8080, Metrics: true, MessageHandler: []chatbotinterfaces.MessageHandler{chatbotmessagehandler.NewPingHandler(), chatbotmessagehandler.NewTimeHandler(nil)}}`
