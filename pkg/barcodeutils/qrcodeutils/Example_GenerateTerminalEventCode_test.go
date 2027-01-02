package qrcodeutils_test

import (
	"context"
	"fmt"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// Generate a QR code containing a calendar event.
func ExampleGenerateTerminalEventCode() {
	ctx := context.Background()

	start := time.Date(2027, 1, 2, 14, 0, 0, 0, time.UTC)

	code := mustutils.Must(qrcodeutils.GenerateTerminalEventCode(ctx, &qrcodeutils.Event{
		Summary:  "Team meeting",
		Location: "Bern",
		Start:    start,
		End:      start.Add(time.Hour),
	}))

	fmt.Println(code)
}
