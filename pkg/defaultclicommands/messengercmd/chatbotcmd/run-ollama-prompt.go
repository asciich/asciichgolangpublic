package chatbotcmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/asciich/asciichgolangpublic/pkg/aiutils/ollamautils"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils/openaiutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/environmentvariables"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

func NewRunOllamaPromptCmd() *cobra.Command {
	const short = "Run a chatbot sending all unknown messages as prompt to ollama until SIGINT or SIGTERM is received."

	cmd := &cobra.Command{
		Use:   "run-ollama-prompt",
		Short: short,
		Long: short + `

The chatbot answers 'ping' with 'pong', 'time', 'date' or 'now' with the current time and 'help' or '?' with the list of all commands.
Every other message is sent as prompt to ollama and the response of the LLM is returned.

Reads the API key from the '` + openaiutils.OPENAI_API_KEY_ENV_VAR + `' env var. If set it is sent
as 'Authorization: Bearer' header. The ollama server can be specified via '--host' or the
'` + openaiutils.OPENAI_BASE_URL_ENV_VAR + `' env var. Missing scheme defaults to 'http', missing
hostname to 'localhost' and missing port to the default ollama port.

The webhook accepts plain text and Zulip outgoing webhook requests (mime type application/json).
If a Zulip token is set, Zulip requests with another token are rejected.
Everybody who is allowed to send messages can use the LLM. Set a Zulip token if the webhook is reachable by others.

LLMs can be slow, but Zulip only waits a few seconds for the answer. Set the Zulip URL and the API key of the
bot (type 'Outgoing webhook') to answer 'thinking...' at once and post the response of the LLM later.
This requires the Zulip token as well.

Usage:
    ` + os.Args[0] + ` messenger chatbot run-ollama-prompt [--host <host>] [--model <model>] [--port <port>] [--metrics] [--zulip-token <token>] [--zulip-url <url>] [--zulip-api-key <key>]

Usage example:
    ` + os.Args[0] + ` messenger chatbot run-ollama-prompt --model TinyLlama --host ollama.example.com:12345

Send a message:
    curl -d 'What is the capital of Switzerland?' localhost:8080/api/v1/webhook/process_message
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			host := mustutils.Must(cmd.Flags().GetString("host"))
			model := mustutils.Must(cmd.Flags().GetString("model"))

			baseUrl := mustutils.Must(ollamautils.GetBaseUrl(ctx, host))

			// Validate the resolved base URL early, so invalid input fails before the chatbot starts.
			mustutils.Must(urlsutils.ParseUrlAsString(ctx, baseUrl, ollamautils.GetUrlParseOptions()))

			apiKey := mustutils.Must(environmentvariables.GetEnvValueAsString(ctx, openaiutils.OPENAI_API_KEY_ENV_VAR, true))

			ollamaHandler := mustutils.Must(chatbotmessagehandler.NewOllamaPromptHandler(
				&chatbotmessagehandleroptions.NewOllamaPromptHandlerOptions{
					BaseUrl:   baseUrl,
					ApiKey:    apiKey,
					ModelName: model,
				},
			))

			runChatbot(
				cmd,
				"ollama-bot",
				"Chatbot answering with an LLM running on ollama.",
				[]chatbotinterfaces.MessageHandler{
					chatbotmessagehandler.NewPingHandler(),
					chatbotmessagehandler.NewTimeHandler(nil),
					ollamaHandler, // Catch-all handler. Must be the last one.
				},
			)
		},
	}

	addChatbotFlags(cmd)

	cmd.Flags().String("host", "", fmt.Sprintf(
		"Host of the ollama server to send the prompt to, e.g. 'localhost:11434'. Missing scheme defaults to 'http', missing hostname to 'localhost' and missing port to '%d'. Can also be read from the '%s' env var.",
		ollamautils.GetDefaultPort(),
		openaiutils.OPENAI_BASE_URL_ENV_VAR,
	))

	cmd.Flags().String("model", "", fmt.Sprintf(
		"Name of the LLM model to use. For a fast response use '%s'. For a good balanced response in quality and speed use '%s'.",
		ollamautils.GetFastModelName(),
		ollamautils.GetModerateSpeedModelName(),
	))

	return cmd
}
