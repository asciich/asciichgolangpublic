# chatbotinterfaces specifications

These are the specifications for the [`chatbotinterfaces` package](README.md).

This document extends the parent specifications [chatbotutils.spec.md](../chatbotutils.spec.md).

## General rules

- This package only contains interfaces and no implementations. Implementations live in [`chatbotutils`](../README.md) or in dedicated handler packages like [`chatbotmessagehandler`](../chatbotmessagehandler/README.md).
- Messages are plain text. A handler processes a single message and returns a single response (stateless).
- Conversations (multiple follow up messages) are currently not in focus and are not part of these interfaces.
- Every handler must specify how specific or open its match is (e.g. exact or relaxed). This is part of the handler's documentation.
- The chatbot passes the message unmodified (raw) to the handlers. Any normalization (e.g. stripping, ignoring case) is the responsibility of the handler.

## Implementation

- `Chatbot` is the interface of a chatbot as created by `chatbotutils.NewChatbot`:
    - `Run(ctx context.Context) error` runs the chatbot and blocks until `ctx` is cancelled or an error occurs. It returns `nil` if the chatbot was stopped by cancelling `ctx`.
- `MessageHandler` is the interface for a single message handler:
    - `Matches(ctx context.Context, message string) (bool, error)` returns `true` if the handler is responsible for the given message. It must be cheap and must not have side effects.
    - `Handle(ctx context.Context, message string) (string, error)` processes the message and returns the response text. It is only called if `Matches` returned `true`.
- `CommandDescriber` is an optional interface a `MessageHandler` can implement to be listed by the `help` command:
    - `Commands() []CommandDescription` returns the commands the handler responds to.
    - `CommandDescription` has the fields `Triggers []string` (the messages triggering the command, e.g. `time`, `date`, `now`) and `Description string` (a short description of what the command does).
    - Handlers which do not implement `CommandDescriber` work as usual but are not listed by the `help` command.
- `DeferredHandler` is an optional interface a `MessageHandler` can implement if it needs a long time to respond (e.g. waiting for an LLM):
    - `HandleDeferred(ctx context.Context, message string) (*DeferredResponse, error)` is called instead of `Handle` if the message source can receive an answer later. It is only called if `Matches` returned `true` and must return quickly.
    - `DeferredResponse` has the fields `Immediate string` (sent at once, e.g. `thinking...`) and `Final func(ctx context.Context) (string, error)` (returns the final response). `Final` must not use the `ctx` passed to `HandleDeferred` since it ends with the request.
    - If the message source can not receive an answer later, `Handle` is used and the caller waits.
- The chatbot calls `Matches` on the handlers in the order of the `MessageHandler` list and executes `Handle` of the first handler that matches. If `Matches` returns an error, processing is aborted and the error is returned.
- `ErrNoMatchingHandler` is returned by the chatbot if no handler matches a message. Use `errors.Is` to check for it.
- Example: A handler with an exact match `TrigGer` only matches the message `TrigGer`. It does not match `trigger` or ` TrigGer `.
