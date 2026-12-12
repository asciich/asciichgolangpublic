package chatbotmessagehandler_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
)

// The ping handler responds with "pong". It uses a relaxed match:
// The message is stripped and compared ignoring case.
func ExampleNewPingHandler() {
	ctx := context.Background()
	handler := chatbotmessagehandler.NewPingHandler()

	matches, _ := handler.Matches(ctx, "  PING\n")
	fmt.Println(matches)

	response, _ := handler.Handle(ctx, "  PING\n")
	fmt.Println(response)

	// Messages which only contain the word do not match.
	matches, _ = handler.Matches(ctx, "ping me later")
	fmt.Println(matches)

	// Output:
	// true
	// pong
	// false
}
