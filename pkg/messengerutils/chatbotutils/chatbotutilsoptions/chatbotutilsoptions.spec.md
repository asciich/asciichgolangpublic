# chatbotutilsoptions specifications

These are the specifications for the [`chatbotutilsoptions` package](README.md).

This document extends the parent specifications [chatbotutils.spec.md](../chatbotutils.spec.md).

Options of [`chatbotutils`](../README.md).

- `NewChatBotOptions`: options for `chatbotutils.NewChatbot`:
    - `Webhook`: enables the webhook webserver.
    - `Port`: port of the webserver. Default is `8080`.
    - `Metrics`: exposes `/metrics`. Requires `Webhook`.
    - `MessageHandler`: list of message handlers (see [`chatbotinterfaces`](../../chatbotinterfaces/README.md)). At least one is required.
- `GetPort()` returns the configured port or the default.
- `Validate()` checks the options.

For specifications see [chatbotutils.spec.md](../chatbotutils.spec.md)
