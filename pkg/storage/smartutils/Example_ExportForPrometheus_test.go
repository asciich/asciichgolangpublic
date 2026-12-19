package smartutils_test

import (
	"context"
	"os/signal"
	"syscall"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

func ExampleExportForPrometheus() {
	// The exporter runs until the context is cancelled (Ctrl+C or SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Export the metrics of two devices at http://127.0.0.1:9100/smart.
	// The data is refreshed every 5 minutes.
	// Options which are not set use the default.
	mustutils.Must0(smartutils.ExportForPrometheus(
		ctx,
		[]string{"/dev/sda", "/dev/nvme0n1"},
		&smartutilsoptions.PrometheusExportOptions{
			ListenAddress:   "127.0.0.1",
			Port:            9100,
			MetricsPath:     "/smart",
			RefreshInterval: 5 * time.Minute,
		},
	))
}
