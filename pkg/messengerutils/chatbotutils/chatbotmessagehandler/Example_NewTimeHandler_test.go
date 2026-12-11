package chatbotmessagehandler_test

import (
	"context"
	"fmt"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotmessagehandler/chatbotmessagehandleroptions"
)

// The time handler responds to "time", "date" or "now" with the current time
// formatted as RFC 3339. Without options (nil) the local time zone and the
// real clock are used. Here a fixed clock is used to get a reproducible output.
func ExampleNewTimeHandler() {
	ctx := context.Background()

	handler := chatbotmessagehandler.NewTimeHandler(&chatbotmessagehandleroptions.NewTimeHandlerOptions{
		Location: time.FixedZone("CET", 3600),
		Now: func() time.Time {
			return time.Date(2026, 12, 12, 0, 27, 0, 0, time.UTC)
		},
	})

	response, _ := handler.Handle(ctx, "Now")
	fmt.Println(response)

	// Output:
	// 2026-12-12T01:27:00+01:00
}
