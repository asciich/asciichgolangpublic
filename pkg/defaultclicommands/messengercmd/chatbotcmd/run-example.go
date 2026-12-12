package chatbotcmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
)

func NewRunExampleCmd() *cobra.Command {
	const short = "Run the example chatbot (ping, time and help) until SIGINT or SIGTERM is received."

	cmd := &cobra.Command{
		Use:   "run-example",
		Short: short,
		Long: short + `

The chatbot answers 'ping' with 'pong', 'time', 'date' or 'now' with the current time and 'help' or '?' with the list of all commands.
Messages are matched relaxed: Whitespace is stripped and the case is ignored.

The webhook accepts plain text and Zulip outgoing webhook requests (mime type application/json).
If a Zulip token is set, Zulip requests with another token are rejected.

The webserver additionally provides the endpoints '/healthz' (liveness) and '/readyz' (readiness).

Usage:
    ` + os.Args[0] + ` messenger chatbot run-example [--port <port>] [--metrics] [--zulip-token <token>]

Usage example:
    ` + os.Args[0] + ` messenger chatbot run-example --port 8080 --metrics

Send a message:
    curl -d 'ping' localhost:8080/api/v1/webhook/process_message

Check the health:
    curl localhost:8080/healthz
    curl localhost:8080/readyz
`,
		Run: func(cmd *cobra.Command, args []string) {
			runChatbot(
				cmd,
				"chatbot",
				"Example chatbot. Answers 'ping' with 'pong' and 'time', 'date' or 'now' with the current time.",
				[]chatbotinterfaces.MessageHandler{
					chatbotmessagehandler.NewPingHandler(),
					chatbotmessagehandler.NewTimeHandler(nil),
				},
			)
		},
	}

	addChatbotFlags(cmd)

	return cmd
}
