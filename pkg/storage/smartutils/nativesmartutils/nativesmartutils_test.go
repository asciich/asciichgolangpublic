package nativesmartutils_test

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/nativesmartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

func getFreePort(t *testing.T) int {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer listener.Close()

	tcpAddr, ok := listener.Addr().(*net.TCPAddr)
	require.True(t, ok)

	return tcpAddr.Port
}

func Test_ExportForPrometheus_InvalidInput(t *testing.T) {
	ctx := context.Background()

	t.Run("no devices", func(t *testing.T) {
		err := nativesmartutils.ExportForPrometheus(ctx, []string{}, nil)
		require.Error(t, err)
	})

	t.Run("device without full path", func(t *testing.T) {
		err := nativesmartutils.ExportForPrometheus(ctx, []string{"sda"}, nil)
		require.Error(t, err)
	})

	t.Run("invalid listen address", func(t *testing.T) {
		err := nativesmartutils.ExportForPrometheus(ctx, []string{"/dev/sda"}, &smartutilsoptions.PrometheusExportOptions{
			ListenAddress: "not-an-ip",
		})
		require.Error(t, err)
	})

	t.Run("invalid port", func(t *testing.T) {
		err := nativesmartutils.ExportForPrometheus(ctx, []string{"/dev/sda"}, &smartutilsoptions.PrometheusExportOptions{
			Port: 70000,
		})
		require.Error(t, err)
	})

	t.Run("metrics path without leading slash", func(t *testing.T) {
		err := nativesmartutils.ExportForPrometheus(ctx, []string{"/dev/sda"}, &smartutilsoptions.PrometheusExportOptions{
			MetricsPath: "metrics",
		})
		require.Error(t, err)
	})

	t.Run("negative refresh interval", func(t *testing.T) {
		err := nativesmartutils.ExportForPrometheus(ctx, []string{"/dev/sda"}, &smartutilsoptions.PrometheusExportOptions{
			RefreshInterval: -time.Second,
		})
		require.Error(t, err)
	})
}

func Test_ExportForPrometheus_FailingDeviceIsExported(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	port := getFreePort(t)

	// This works with and without an installed smartctl and without root privileges:
	// The device does not exist and the refresh fails, which is reported by the metric 'smart_scrape_success'.
	done := make(chan error, 1)
	go func() {
		done <- nativesmartutils.ExportForPrometheus(
			ctx,
			[]string{"/dev/doesnotexist"},
			&smartutilsoptions.PrometheusExportOptions{
				ListenAddress:   "127.0.0.1",
				Port:            port,
				MetricsPath:     "/smart",
				RefreshInterval: time.Hour,
			},
		)
	}()

	metricsUrl := mustutils.Must(urlsutils.ParseUrlAsString(ctx, fmt.Sprintf("http://127.0.0.1:%d/smart", port), nil))

	var body string
	require.Eventually(t, func() bool {
		resp, err := http.Get(metricsUrl)
		if err != nil {
			return false
		}
		defer resp.Body.Close()

		content, err := io.ReadAll(resp.Body)
		if err != nil {
			return false
		}

		body = string(content)
		return resp.StatusCode == http.StatusOK
	}, 10*time.Second, 100*time.Millisecond)

	require.Contains(t, body, `smart_scrape_success{device="doesnotexist"} 0`)
	require.Contains(t, body, `smart_last_scrape_timestamp_seconds{device="doesnotexist"} `)
	require.False(t, strings.Contains(body, "smart_device_ok{"), "other metrics are removed if the refresh failed")

	cancel()

	select {
	case err := <-done:
		require.NoError(t, err, "cancelling the context is a regular way to stop the exporter")
	case <-time.After(10 * time.Second):
		require.Fail(t, "The exporter did not stop after the context was cancelled.")
	}
}
