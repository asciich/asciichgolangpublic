package chatbotgeneric_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotgeneric"
)

// The chatbot provides the mime type of the received message in the context.
// Handlers read it with GetMimeType. It is an empty string if no mime type is set.
func ExampleWithMimeType() {
	ctx := chatbotgeneric.WithMimeType(context.Background(), "text/plain")

	fmt.Println(chatbotgeneric.GetMimeType(ctx))
	fmt.Println(chatbotgeneric.GetMimeType(context.Background()) == "")

	// Output:
	// text/plain
	// true
}
