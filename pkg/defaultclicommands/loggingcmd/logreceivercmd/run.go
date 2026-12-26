package logreceivercmd

import (
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/logging/logutils/logreceiverutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewRunCmd() *cobra.Command {
	const short = "Receive logs (RFC5424, RFC3164 or any other text) over TCP and/or UDP and write them as json lines to stdout."

	cmd := &cobra.Command{
		Use:   "run",
		Short: short,
		Long: short + `

The log format is detected automatically. Every received log is written as one json object per line.
Every json object contains the field "received_log": true to distinguish received logs from other json logs.

At least one of --tcp-port and --udp-port is required. Both can be used at the same time.
Stops on SIGINT / SIGTERM.

Usage:
    ` + os.Args[0] + ` logging log-receiver run [--tcp-port <port>] [--udp-port <port>]

Usage example:
    ` + os.Args[0] + ` logging log-receiver run --tcp-port 1514 --udp-port 1514
`,

		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			tcpPort := mustutils.Must(cmd.Flags().GetInt("tcp-port"))
			udpPort := mustutils.Must(cmd.Flags().GetInt("udp-port"))

			if tcpPort == 0 && udpPort == 0 {
				logging.LogFatal("Please specify at least one of --tcp-port and --udp-port.")
			}

			ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
			defer stop()

			readers := []io.Reader{}

			if tcpPort != 0 {
				readers = append(readers, mustutils.Must(logreceiverutils.ReceiveTcpAsJsonLinesIoReader(ctx, tcpPort)))
			}

			if udpPort != 0 {
				readers = append(readers, mustutils.Must(logreceiverutils.ReceiveUdpAsJsonLinesIoReader(ctx, udpPort)))
			}

			mustutils.Must0(logreceiverutils.CopyJsonLines(ctx, os.Stdout, readers...))
		},
	}

	cmd.Flags().Int("tcp-port", 0, "TCP port to receive logs on. 0 (default) disables the TCP receiver.")
	cmd.Flags().Int("udp-port", 0, "UDP port to receive logs on. 0 (default) disables the UDP receiver.")

	return cmd
}
