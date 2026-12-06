package textutils_test

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/textutils"
)

func ExampleContainsPhoneNumber() {
	// A phone number can be embedded in a text. Separators like spaces, '-', '.' and '/' are supported.
	fmt.Println(mustutils.Must(textutils.ContainsPhoneNumber("Call me on +41 79 111 22 33 tomorrow.")))

	// Numbers of other European countries are detected in the international format.
	fmt.Println(mustutils.Must(textutils.ContainsPhoneNumber("Rufnummer: +49 170 1234567")))

	// Dates and other digit sequences are not phone numbers.
	fmt.Println(mustutils.Must(textutils.ContainsPhoneNumber("Meeting at 14:30 on 06.12.2026")))

	// Output:
	// true
	// true
	// false
}
