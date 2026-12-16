# chatbotutilsoptions

Options of [`chatbotutils`](../README.md).

- `NewChatBotOptions`: options for `chatbotutils.NewChatbot`:
    - `Name`: name of the chatbot shown by the `help` command. Default is `chatbot`.
    - `Description`: description of the chatbot shown by the `help` command. Default is `A simple stateless chatbot.`.
    - `Webhook`: enables the webhook webserver.
    - `Port`: port of the webserver. Default is `8080`.
    - `Metrics`: exposes `/metrics`. Requires `Webhook`.
    - `ZulipToken`: token of the Zulip outgoing webhook bot. If set, Zulip requests must contain the same token. If empty the token is not checked.
    - `ZulipUrl`: URL of the Zulip server (missing scheme defaults to `https`). Together with `ZulipApiKey` slow handlers can post their answer later. Requires `ZulipToken`.
    - `ZulipApiKey`: API key of the Zulip outgoing webhook bot. Requires `ZulipUrl`.
    - `MessageHandler`: list of message handlers (see [`chatbotinterfaces`](../chatbotinterfaces/README.md)). At least one is required. A help handler is added automatically in front of them.
- `GetName()` and `GetDescription()` return the configured value or the default.
- `GetPort()` returns the configured port or the default.
- `IsZulipApiConfigured()` and `GetZulipUrl()` provide the Zulip API configuration.
- `Validate()` checks the options.

## Specifications

For specifications see [chatbotutilsoptions.spec.md](chatbotutilsoptions.spec.md)
