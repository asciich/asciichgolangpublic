package generatecmd

import (
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Parses an optional RFC 3339 time. An empty value results in the zero time.
func parseEventTime(flagName string, value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}

	ret, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return time.Time{}, tracederrors.TracedErrorf("Invalid value '%s' for --%s. Expected RFC 3339 like '2027-01-02T14:00:00+01:00': %w", value, flagName, err)
	}

	return ret, nil
}

func NewEventCmd() *cobra.Command {
	const short = "Generate a QR code containing a calendar event."

	cmd := &cobra.Command{
		Use:   "event",
		Short: short,
		Long: short + `

Start and end are given in RFC 3339 format and are written to the QR code in UTC.

Usage:
    ` + os.Args[0] + ` barcode qrcode generate event --summary <summary> --start <start> [--end <end>] [--location <location>] [--description <description>]

Usage example:
    ` + os.Args[0] + ` barcode qrcode generate event --summary "Team meeting" --start 2027-01-02T14:00:00+01:00 --end 2027-01-02T15:00:00+01:00 --location Bern
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			start := mustutils.Must(parseEventTime("start", mustutils.Must(cmd.Flags().GetString("start"))))
			end := mustutils.Must(parseEventTime("end", mustutils.Must(cmd.Flags().GetString("end"))))

			event := &qrcodeutils.Event{
				Summary:     mustutils.Must(cmd.Flags().GetString("summary")),
				Description: mustutils.Must(cmd.Flags().GetString("description")),
				Location:    mustutils.Must(cmd.Flags().GetString("location")),
				Start:       start,
				End:         end,
			}

			code := mustutils.Must(qrcodeutils.GenerateTerminalEventCode(ctx, event))

			fmt.Println(code)
		},
	}

	cmd.Flags().String("summary", "", "Summary (title) of the event")
	cmd.Flags().String("start", "", "Start of the event in RFC 3339 format")
	cmd.Flags().String("end", "", "End of the event in RFC 3339 format. Must not be before the start.")
	cmd.Flags().String("location", "", "Location of the event")
	cmd.Flags().String("description", "", "Description of the event")

	mustutils.Must0(cmd.MarkFlagRequired("summary"))
	mustutils.Must0(cmd.MarkFlagRequired("start"))

	return cmd
}
