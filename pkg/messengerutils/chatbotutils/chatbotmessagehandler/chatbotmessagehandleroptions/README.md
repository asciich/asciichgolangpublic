# chatbotmessagehandleroptions

Options of the handlers provided by [`chatbotmessagehandler`](../README.md).

- `NewTimeHandlerOptions`: options for `NewTimeHandler`.
    - `Location`: time zone used in the response. Default is `time.Local`.
    - `Now`: time source. Default is `time.Now`.
- `NewHelpHandlerOptions`: options for `NewHelpHandler`.
    - `Name`: name of the chatbot. Default is `chatbot`.
    - `Description`: description of the chatbot. Default is empty (not shown).
    - `MessageHandler`: handlers whose commands are listed (see `CommandDescriber` in [`chatbotinterfaces`](../../chatbotinterfaces/README.md)).
- `NewOllamaPromptHandlerOptions`: options for `NewOllamaPromptHandler`.
    - `BaseUrl`: URL of the ollama server. Required.
    - `ApiKey`: sent as `Authorization: Bearer` header. Default is empty.
    - `ModelName`: name of the LLM model. Default is empty (default of `ollamautils`).

For specifications see [chatbotmessagehandler.spec.md](../chatbotmessagehandler.spec.md)
