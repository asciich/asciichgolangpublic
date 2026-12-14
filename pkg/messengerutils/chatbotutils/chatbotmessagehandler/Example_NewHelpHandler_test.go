package chatbotmessagehandler_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
)

// The help handler responds to "help" or "?" with the name and the description of
// the chatbot followed by the commands of all handlers describing themselves.
// The chatbot created by chatbotutils.NewChatbot already includes a help handler.
func ExampleNewHelpHandler() {
	ctx := context.Background()

	handler := chatbotmessagehandler.NewHelpHandler(&chatbotmessagehandleroptions.NewHelpHandlerOptions{
		Name:        "my-bot",
		Description: "A small example bot.",
		MessageHandler: []chatbotinterfaces.MessageHandler{
			chatbotmessagehandler.NewPingHandler(),
			chatbotmessagehandler.NewTimeHandler(nil),
		},
	})

	response, _ := handler.Handle(ctx, "help")
	fmt.Println(response)

	// Output:
	// my-bot
	//
	// A small example bot.
	//
	// Commands:
	//
	// - help, ?: Shows the name and description of the chatbot and the list of all commands.
	// - ping: Responds with pong.
	// - time, date, now: Responds with the current time (RFC 3339).
}
