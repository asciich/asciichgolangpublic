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

const (
	// zulipTokenEnvVar is the environment variable used if --zulip-token is not set.
	// Prefer it over the flag since arguments are visible in the process list.
	zulipTokenEnvVar = "CHATBOT_ZULIP_TOKEN"

	// zulipUrlEnvVar is the environment variable used if --zulip-url is not set.
	zulipUrlEnvVar = "CHATBOT_ZULIP_URL"

	// zulipApiKeyEnvVar is the environment variable used if --zulip-api-key is not set.
	// Prefer it over the flag since arguments are visible in the process list.
	zulipApiKeyEnvVar = "CHATBOT_ZULIP_API_KEY"
)

// addChatbotFlags adds the flags shared by all commands starting a chatbot.
func addChatbotFlags(cmd *cobra.Command) {
	cmd.Flags().Int("port", chatbotutilsoptions.DefaultPort, fmt.Sprintf("Port of the webhook webserver. Default is '%d'.", chatbotutilsoptions.DefaultPort))
	cmd.Flags().Bool("metrics", false, "Additionally expose the '/metrics' endpoint on the same port.")
	cmd.Flags().String("zulip-token", "", "Token of the Zulip outgoing webhook bot. Zulip requests with another token are rejected. Default is the environment variable '"+zulipTokenEnvVar+"'. If both are empty the token is not checked.")
	cmd.Flags().String("zulip-url", "", "URL of the Zulip server, e.g. 'https://chat.example.org'. Missing scheme defaults to 'https'. Together with the API key slow answers (e.g. of an LLM) are posted later by the bot. Default is the environment variable '"+zulipUrlEnvVar+"'. Requires the Zulip token.")
	cmd.Flags().String("zulip-api-key", "", "API key of the Zulip outgoing webhook bot to post slow answers later. Default is the environment variable '"+zulipApiKeyEnvVar+"'. Requires the Zulip URL.")
}

// getFlagOrEnv returns the value of the flag or the value of the environment variable if the flag is empty.
func getFlagOrEnv(cmd *cobra.Command, flagName string, envVar string) string {
	ret := mustutils.Must(cmd.Flags().GetString(flagName))
	if ret == "" {
		ret = os.Getenv(envVar)
	}

	return ret
}

// runChatbot starts a chatbot with the given handlers until SIGINT or SIGTERM is received.
//
// The 'help' command is added automatically by chatbotutils.NewChatbot.
func runChatbot(cmd *cobra.Command, name string, description string, handlers []chatbotinterfaces.MessageHandler) {
	ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

	port := mustutils.Must(cmd.Flags().GetInt("port"))
	metrics := mustutils.Must(cmd.Flags().GetBool("metrics"))

	bot := mustutils.Must(chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
		Name:           name,
		Description:    description,
		Webhook:        true,
		Port:           port,
		Metrics:        metrics,
		ZulipToken:     getFlagOrEnv(cmd, "zulip-token", zulipTokenEnvVar),
		ZulipUrl:       getFlagOrEnv(cmd, "zulip-url", zulipUrlEnvVar),
		ZulipApiKey:    getFlagOrEnv(cmd, "zulip-api-key", zulipApiKeyEnvVar),
		MessageHandler: handlers,
	}))

	// Cancelling the context stops the chatbot gracefully.
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mustutils.Must0(bot.Run(ctx))
}
