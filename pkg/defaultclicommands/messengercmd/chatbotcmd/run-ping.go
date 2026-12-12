package chatbotcmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
)

func NewRunPingCmd() *cobra.Command {
	const short = "Run the ping chatbot (ping and help only) until SIGINT or SIGTERM is received."

	cmd := &cobra.Command{
		Use:   "run-ping",
		Short: short,
		Long: short + `

The chatbot answers 'ping' with 'pong' and 'help' or '?' with the list of all commands.
Messages are matched relaxed: Whitespace is stripped and the case is ignored.

The webhook accepts plain text and Zulip outgoing webhook requests (mime type application/json).
If a Zulip token is set, Zulip requests with another token are rejected.

The webserver additionally provides the endpoints '/healthz' (liveness) and '/readyz' (readiness).

Usage:
    ` + os.Args[0] + ` messenger chatbot run-ping [--port <port>] [--metrics] [--zulip-token <token>]

Usage example:
    ` + os.Args[0] + ` messenger chatbot run-ping --port 8080

Send a message:
    curl -d 'ping' localhost:8080/api/v1/webhook/process_message
`,
		Run: func(cmd *cobra.Command, args []string) {
			runChatbot(
				cmd,
				"ping-bot",
				"Answers 'ping' with 'pong'.",
				[]chatbotinterfaces.MessageHandler{
					chatbotmessagehandler.NewPingHandler(),
				},
			)
		},
	}

	addChatbotFlags(cmd)

	return cmd
}
