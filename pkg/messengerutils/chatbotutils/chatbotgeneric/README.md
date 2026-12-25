# chatbotgeneric

Small generic helpers for chatbot packages. It has no dependencies on other chatbot packages.

- `MatchRelaxed(message, expected...)`: relaxed match. The message and the expected values are stripped and compared ignoring case. The whole message must match.

- `WithMimeType(ctx, mimeType)` / `GetMimeType(ctx)`: The chatbot provides the mime type of the received message in the context. Handlers read it with `GetMimeType`. It is an empty string if no mime type is set.

Used by [`chatbotmessagehandler`](../chatbotmessagehandler/README.md) and can be used by custom implementations of `MessageHandler` from [`chatbotinterfaces`](../chatbotinterfaces/README.md).

## Examples

- [Example_MatchRelaxed_test.go](Example_MatchRelaxed_test.go)
- [Example_WithMimeType_test.go](Example_WithMimeType_test.go)

## Specifications

For specifications see [chatbotgeneric.spec.md](chatbotgeneric.spec.md)
