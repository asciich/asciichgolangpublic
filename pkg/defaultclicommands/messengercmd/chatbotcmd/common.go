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
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// zulipTokenEnvVar is the environment variable used if --zulip-token is not set.
// Prefer it over the flag since arguments are visible in the process list.
const zulipTokenEnvVar = "CHATBOT_ZULIP_TOKEN"

// addChatbotFlags adds the flags shared by all commands starting a chatbot.
func addChatbotFlags(cmd *cobra.Command) {
	cmd.Flags().Int("port", chatbotutilsoptions.DefaultPort, fmt.Sprintf("Port of the webhook webserver. Default is '%d'.", chatbotutilsoptions.DefaultPort))
	cmd.Flags().Bool("metrics", false, "Additionally expose the '/metrics' endpoint on the same port.")
	cmd.Flags().String("zulip-token", "", "Token of the Zulip outgoing webhook bot. Zulip requests with another token are rejected. Default is the environment variable '"+zulipTokenEnvVar+"'. If both are empty the token is not checked.")
}

// runChatbot starts a chatbot with the given handlers until SIGINT or SIGTERM is received.
//
// The 'help' command is added automatically by chatbotutils.NewChatbot.
func runChatbot(cmd *cobra.Command, name string, description string, handlers []chatbotinterfaces.MessageHandler) {
	ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

	port := mustutils.Must(cmd.Flags().GetInt("port"))
	metrics := mustutils.Must(cmd.Flags().GetBool("metrics"))

	zulipToken := mustutils.Must(cmd.Flags().GetString("zulip-token"))
	if zulipToken == "" {
		zulipToken = os.Getenv(zulipTokenEnvVar)
	}

	bot := mustutils.Must(chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
		Name:           name,
		Description:    description,
		Webhook:        true,
		Port:           port,
		Metrics:        metrics,
		ZulipToken:     zulipToken,
		MessageHandler: handlers,
	}))

	// Cancelling the context stops the chatbot gracefully.
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mustutils.Must0(bot.Run(ctx))
}
