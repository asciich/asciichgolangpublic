package chatbotcmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewRunCmd() *cobra.Command {
	const short = "Run the chatbot with a webhook until SIGINT or SIGTERM is received."

	cmd := &cobra.Command{
		Use:   "run",
		Short: short,
		Long: short + `

The chatbot answers 'ping' with 'pong' and 'time', 'date' or 'now' with the current time.
Messages are matched relaxed: Whitespace is stripped and the case is ignored.

Usage:
    ` + os.Args[0] + ` messenger chatbot run [--port <port>] [--metrics]

Usage example:
    ` + os.Args[0] + ` messenger chatbot run --port 8080 --metrics

Send a message:
    curl -d 'ping' localhost:8080/api/v1/webhook/process_message
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			port := mustutils.Must(cmd.Flags().GetInt("port"))
			metrics := mustutils.Must(cmd.Flags().GetBool("metrics"))

			bot := mustutils.Must(chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
				Webhook: true,
				Port:    port,
				Metrics: metrics,
				MessageHandler: []chatbotinterfaces.MessageHandler{
					chatbotmessagehandler.NewPingHandler(),
					chatbotmessagehandler.NewTimeHandler(nil),
				},
			}))

			// Cancelling the context stops the chatbot gracefully.
			ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
			defer stop()

			mustutils.Must0(bot.Run(ctx))
		},
	}

	cmd.Flags().Int("port", chatbotutilsoptions.DefaultPort, fmt.Sprintf("Port of the webhook webserver. Default is '%d'.", chatbotutilsoptions.DefaultPort))
	cmd.Flags().Bool("metrics", false, "Additionally expose the '/metrics' endpoint on the same port.")

	return cmd
}
