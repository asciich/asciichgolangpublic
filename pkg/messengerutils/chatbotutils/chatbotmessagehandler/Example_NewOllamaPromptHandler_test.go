package chatbotmessagehandler_test

import (
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
)

// The ollama prompt handler sends every message as prompt to ollama and responds
// with the answer of the LLM. It matches everything, so it has to be the last
// handler in the list. The handlers in front keep their specific commands.
//
// Without an "// Output:" comment this example is only compiled and not executed,
// since it needs a running ollama server.
func ExampleNewOllamaPromptHandler() {
	ollamaHandler, err := chatbotmessagehandler.NewOllamaPromptHandler(&chatbotmessagehandleroptions.NewOllamaPromptHandlerOptions{
		BaseUrl:   "http://localhost:11434",
		ModelName: "TinyLlama",
	})
	if err != nil {
		return
	}

	_ = []chatbotinterfaces.MessageHandler{
		chatbotmessagehandler.NewPingHandler(), // Specific handlers first.
		ollamaHandler,                          // Catch-all handler last.
	}
}
