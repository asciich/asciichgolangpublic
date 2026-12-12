package chatbotgeneric_test

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/messengerutils/chatbotutils/chatbotgeneric"
)

// MatchRelaxed strips the message and compares it ignoring case.
// The whole message must match one of the expected values.
func ExampleMatchRelaxed() {
	// Whitespace and case are ignored.
	fmt.Println(chatbotgeneric.MatchRelaxed(" PiNg\n", "ping"))

	// Multiple expected values: one match is enough.
	fmt.Println(chatbotgeneric.MatchRelaxed("Now", "time", "date", "now"))

	// The whole message must match. A contained word is not enough.
	fmt.Println(chatbotgeneric.MatchRelaxed("what time is it", "time"))

	// Output:
	// true
	// true
	// false
}
