package chatbotutils_test

import (
	"context"
	"log"
	"os/signal"
	"syscall"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotutilsoptions"
)

// NewChatbot creates a chatbot with a webhook and metrics. The message handlers
// are executed in the given order. The first matching handler wins.
//
// Without an "// Output:" comment this example is only compiled and not executed,
// since it starts a webserver.
//
// Send a message:
//
//	curl -d 'ping' localhost:8080/api/v1/webhook/process_message
func ExampleNewChatbot() {
	bot, err := chatbotutils.NewChatbot(&chatbotutilsoptions.NewChatBotOptions{
		Webhook: true,
		Port:    8080,
		Metrics: true,
		MessageHandler: []chatbotinterfaces.MessageHandler{
			chatbotmessagehandler.NewPingHandler(),
			chatbotmessagehandler.NewTimeHandler(nil),
		},
	})
	if err != nil {
		log.Fatal(err)
	}

	// Run until SIGINT or SIGTERM. Cancelling the context stops the chatbot gracefully.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err = bot.Run(ctx)
	if err != nil {
		log.Fatal(err)
	}
}
