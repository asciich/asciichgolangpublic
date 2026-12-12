# chatbotmessagehandler specifications

These are the specifications for the [`chatbotmessagehandler` package](README.md).

This document extends the parent specifications [chatbotutils.spec.md](../chatbotutils.spec.md).

## General rules

- This package provides reusable message handlers which implement `MessageHandler` of [`chatbotinterfaces`](../chatbotinterfaces/README.md).
- Every handler is stateless and processes a single message.
- Match strictness: All handlers in this package use a relaxed match by calling `MatchRelaxed` of [`chatbotgeneric`](../chatbotgeneric/README.md). The message is stripped (leading and trailing whitespace removed) and compared ignoring case.
- Relaxed matching is a decision of this package only. Other handlers can define an exact match (e.g. only `TrigGer`) by implementing `chatbotinterfaces.MessageHandler` themselves.

## Implementation

- `NewPingHandler() chatbotinterfaces.MessageHandler` returns a handler which:
    - Matches the message `ping` (relaxed).
    - Responds with `pong`.
- `NewTimeHandler(options *chatbotmessagehandleroptions.NewTimeHandlerOptions) chatbotinterfaces.MessageHandler` returns a handler which:
    - Matches the messages `time`, `date` or `now` (relaxed).
    - Responds with the current time formatted as RFC 3339, e.g. `2026-12-12T00:27:00+01:00`.
    - Accepts `nil` as options, in which case all defaults are used.
- `Handle` must only be called after `Matches` returned `true`. Otherwise an error wrapping `chatbotinterfaces.ErrNoMatchingHandler` is returned.
    - The handlers do not log the message. If no handler took a request, this is logged by [`chatbotutils`](../README.md).
- Example usage:
    - `MessageHandler: []chatbotinterfaces.MessageHandler{NewPingHandler(), NewTimeHandler(nil)}`

## Options

The options are defined in the sub package [`chatbotmessagehandleroptions`](chatbotmessagehandleroptions/README.md).

- `NewTimeHandlerOptions` has the following optional fields:
    - `Location *time.Location` is the time zone used in the response. Default is `time.Local`.
    - `Now func() time.Time` is the time source. Default is `time.Now`. It is mainly used to make the handler testable.
- The getters `GetLocation()` and `GetNow()` return the configured value or the default. They can be called on a `nil` receiver.
