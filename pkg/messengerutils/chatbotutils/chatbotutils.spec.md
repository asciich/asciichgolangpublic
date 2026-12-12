# chatbotutils specifications

These are the specifications for the [`chatbotutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## General rules

- Processing a message means processing a single message and generate a response. This approach is stateless, one of the simplest examples is a `ping` message which is returned by `pong`.
- Processing a conversation means to process multiple follow up messages as a conversation. This is currently not in focus and might be implemented later.
- The message is passed unmodified (raw) to the message handlers. How specific or open a match is, is defined by each handler (see [`chatbotinterfaces`](../chatbotinterfaces/README.md)).

## Implementation

- With `NewChatbot(options *chatbotutilsoptions.NewChatBotOptions) (chatbotinterfaces.Chatbot, error)` a new bot is generated. It returns an error if the options are invalid (see [Options](#options)), so an invalid configuration fails at startup and not at the first request. The created chatbot object provides a `Run(ctx context.Context) error` function to actually run the chatbot.
- If `Webhook: true` in `NewChatBotOptions` is set the chatbot starts a webserver on the specified `Port` providing `/api/v1/webhook/process_message`. The message can be sent as plain text using Post and the returned text will be the response.
    - The response is plain text with status `200`.
    - If no handler matches (`chatbotinterfaces.ErrNoMatchingHandler`) the status is `404` and the body is `no matching message handler`.
    - Any other processing error results in `500` and the body `internal server error`. The details are logged and not sent to the client.
    - Requests which are not `POST` result in `405`.
    - The request body is limited to 1 MiB. Larger requests result in `413`.
- If `Metrics: true` in `NewChatBotOptions` is set additionally the `/metrics` endpoint is exposed in the Prometheus format providing metrics:
    - How many request per second: The counter `chatbot_requests_total` (label `status` with the HTTP status code) counts all requests to the webhook. The rate per second is calculated by Prometheus, e.g. `rate(chatbot_requests_total[1m])`.
    - Request Duration percentile: The summary `chatbot_request_duration_seconds` provides the quantiles `0.5`, `0.9` and `0.99`.
- The `MessageHandler: []chatbotinterfaces.MessageHandler` option can be used to define all message handlers the chatbot should use. The first matching handler in the list is executed. If no handler matches the result is `chatbotinterfaces.ErrNoMatchingHandler`.
- `Run` logs a started and a finished message. It stops gracefully when its context is cancelled and returns `nil` in this case. Requests which are still running are given 5 seconds to finish.
- Reusable message handlers like `ping` and `time` are provided by [`chatbotmessagehandler`](../chatbotmessagehandler/README.md).

## Options

The options are defined in the sub package [`chatbotutilsoptions`](chatbotutilsoptions/README.md).

- Options are passed as a pointer. All fields are optional unless stated otherwise.
- Invalid combinations of options are not silently ignored. They are reported as an error by `NewChatbot`.
- `NewChatBotOptions` has the following fields:
    - `Webhook bool` enables the webhook. If `true` the chatbot starts a webserver providing `/api/v1/webhook/process_message`. Default is `false`.
    - `Port int` is the port the webserver listens on. `0` means not set and results in the default `8080`. It is only used if `Webhook` is `true`.
    - `Metrics bool` additionally exposes the `/metrics` endpoint on the same webserver. Default is `false`.
    - `MessageHandler []chatbotinterfaces.MessageHandler` is the list of message handlers. The first matching handler is executed. It is required and must contain at least one handler.
- `GetPort() (int, error)` returns the configured port or the default `8080` if `Port` is `0`. It returns an error if the port is not between `1` and `65535`.
- `Validate() error` checks the options:
    - `Metrics: true` requires `Webhook: true`, since the metrics are served by the webserver of the webhook.
    - `Port` must be `0` (default) or between `1` and `65535`.
    - `MessageHandler` must not be empty and must not contain a `nil` handler.
    - At least one input channel must be enabled. Currently the webhook is the only one, so `Webhook: true` is required.
    - The options themselves must not be `nil`.
- Example usage:
    - `&chatbotutilsoptions.NewChatBotOptions{Webhook: true, Port: 8080, Metrics: true, MessageHandler: []chatbotinterfaces.MessageHandler{chatbotmessagehandler.NewPingHandler(), chatbotmessagehandler.NewTimeHandler(nil)}}`
