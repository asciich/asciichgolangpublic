# chatbotmessagehandler specifications

These are the specifications for the [`chatbotmessagehandler` package](README.md).

This document extends the parent specifications [chatbotutils.spec.md](../chatbotutils.spec.md).

## General rules

- This package provides reusable message handlers which implement `MessageHandler` of [`chatbotinterfaces`](../chatbotinterfaces/README.md).
- Every handler is stateless and processes a single message.
- Match strictness: All handlers in this package use a relaxed match by calling `MatchRelaxed` of [`chatbotgeneric`](../chatbotgeneric/README.md). The message is stripped (leading and trailing whitespace removed) and compared ignoring case. The only exception is the catch-all handler `NewOllamaPromptHandler`, which documents its own strictness.
- Relaxed matching is a decision of this package only. Other handlers can define an exact match (e.g. only `TrigGer`) by implementing `chatbotinterfaces.MessageHandler` themselves.
- All handlers in this package implement `CommandDescriber` of [`chatbotinterfaces`](../chatbotinterfaces/README.md), so they are listed by the `help` command.

## Implementation

- `NewPingHandler() chatbotinterfaces.MessageHandler` returns a handler which:
    - Matches the message `ping` (relaxed).
    - Responds with `pong`.
    - Describes its command as `ping`: `Responds with pong.`
- `NewTimeHandler(options *chatbotmessagehandleroptions.NewTimeHandlerOptions) chatbotinterfaces.MessageHandler` returns a handler which:
    - Matches the messages `time`, `date` or `now` (relaxed).
    - Responds with the current time formatted as RFC 3339, e.g. `2026-12-12T00:27:00+01:00`.
    - Accepts `nil` as options, in which case all defaults are used.
    - Describes its command as `time, date, now`: `Responds with the current time (RFC 3339).`
- `NewHelpHandler(options *chatbotmessagehandleroptions.NewHelpHandlerOptions) chatbotinterfaces.MessageHandler` returns a handler which:
    - Matches the messages `help` or `?` (relaxed).
    - Responds with the name of the chatbot, the description of the chatbot and a list of all known commands with their description.
    - The list starts with the command of the help handler itself followed by the commands of the handlers in `options.MessageHandler`, in the given order. Only handlers implementing `CommandDescriber` are listed.
    - The description is omitted if it is empty. The commands are listed as `- <trigger>, <trigger>: <description>`.
    - The response is plain text which is valid Markdown as well, so chat systems like Zulip render it as list.
    - Accepts `nil` as options, in which case all defaults are used.
    - Is already included in every chatbot created by [`chatbotutils`](../README.md) (see there).
    - Example response:
        ```text
        my-bot

        A small example bot.

        Commands:

        - help, ?: Shows the name and description of the chatbot and the list of all commands.
        - ping: Responds with pong.
        - time, date, now: Responds with the current time (RFC 3339).
        ```
- `NewOllamaPromptHandler(options *chatbotmessagehandleroptions.NewOllamaPromptHandlerOptions) (chatbotinterfaces.MessageHandler, error)` returns a handler which sends the message as prompt to ollama and responds with the answer of the LLM. It provides the same functionality as the CLI command `ai ollama send-prompt`, with the message as prompt:
    - Match strictness: catch-all. It matches every message except blank messages (empty or only whitespace). Blank messages are not sent to the LLM.
    - Because it takes everything the handlers in front did not take, it must be the last handler in the list.
    - Sends the unmodified message using `SendPrompt` of `ollamautils`.
    - Returns an error if `options` is `nil` or `BaseUrl` is empty. This way a wrong configuration fails at startup.
    - Implements `DeferredHandler` of [`chatbotinterfaces`](../chatbotinterfaces/README.md): `HandleDeferred` returns the immediate response `thinking...` and a final function sending the prompt to ollama. This way the chatbot can answer slow LLM requests later (see [`chatbotutils`](../README.md)). `Handle` waits for the response of the LLM.
    - If the request to ollama fails the error is returned by `Handle` and by the final function.
    - Only the size of the prompt is logged, not its content.
    - Sending images is not supported.
    - Describes its command as `any other message`: `Sends the message as prompt to ollama and responds with the answer of the LLM.`
- `Handle` must only be called after `Matches` returned `true`. Otherwise an error wrapping `chatbotinterfaces.ErrNoMatchingHandler` is returned.
    - The handlers do not log the message. If no handler took a request, this is logged by [`chatbotutils`](../README.md).
- Example usage:
    - `MessageHandler: []chatbotinterfaces.MessageHandler{NewPingHandler(), NewTimeHandler(nil), ollamaPromptHandler}`

## Options

The options are defined in the sub package [`chatbotmessagehandleroptions`](chatbotmessagehandleroptions/README.md).

- `NewTimeHandlerOptions` has the following optional fields:
    - `Location *time.Location` is the time zone used in the response. Default is `time.Local`.
    - `Now func() time.Time` is the time source. Default is `time.Now`. It is mainly used to make the handler testable.
- The getters `GetLocation()` and `GetNow()` return the configured value or the default. They can be called on a `nil` receiver.
- `NewHelpHandlerOptions` has the following optional fields:
    - `Name string` is the name of the chatbot. Default is `chatbot`.
    - `Description string` is the description of the chatbot. Default is empty, which means the description is not shown.
    - `MessageHandler []chatbotinterfaces.MessageHandler` are the handlers whose commands are listed.
- The getters `GetName()`, `GetDescription()` and `GetMessageHandler()` return the configured value (stripped, or a copy of the list) or the default. They can be called on a `nil` receiver.
- `NewOllamaPromptHandlerOptions` has the following fields:
    - `BaseUrl string` is the URL of the ollama server. Required. It has to be resolved and validated by the caller (e.g. using `ollamautils.GetBaseUrl` and `urlsutils`).
    - `ApiKey string` is sent as `Authorization: Bearer` header. Default is empty.
    - `ModelName string` is the name of the LLM model. Default is empty, which means the default of `ollamautils` is used.
- `GetBaseUrl() (string, error)` returns the stripped base URL and an error if the options are `nil` or the base URL is empty. `GetApiKey()` and `GetModelName()` return the configured value or an empty string. They can be called on a `nil` receiver.
