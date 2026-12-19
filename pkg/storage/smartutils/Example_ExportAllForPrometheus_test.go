package smartutils_test

import (
	"context"
	"os/signal"
	"syscall"

	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
)

func ExampleExportAllForPrometheus() {
	// The exporter runs until the context is cancelled (Ctrl+C or SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Export the metrics of all physical devices using the defaults:
	// 0.0.0.0:9633/metrics, refreshed every 10 minutes.
	mustutils.Must0(smartutils.ExportAllForPrometheus(ctx, nil))
}
