package smartutilsoptions

import "time"

// Default values used if an option is not set.
const (
	DefaultListenAddress   = "0.0.0.0"
	DefaultPort            = 9633
	DefaultMetricsPath     = "/metrics"
	DefaultRefreshInterval = 10 * time.Minute
)

// Options of the Prometheus exporter.
//
// The zero value of a field means "not set, use the default".
// A nil *PrometheusExportOptions behaves like an empty one.
type PrometheusExportOptions struct {
	// IP address to bind to.
	ListenAddress string

	// Port to listen on.
	Port int

	// Path of the metrics endpoint. Must start with '/'.
	MetricsPath string

	// Interval of the background refresh.
	RefreshInterval time.Duration

	// Thresholds used for the metric 'smart_device_ok'.
	CheckThresholds *CheckThresholds
}

func (p *PrometheusExportOptions) GetListenAddress() string {
	if p == nil || p.ListenAddress == "" {
		return DefaultListenAddress
	}

	return p.ListenAddress
}

func (p *PrometheusExportOptions) GetPort() int {
	if p == nil || p.Port == 0 {
		return DefaultPort
	}

	return p.Port
}

func (p *PrometheusExportOptions) GetMetricsPath() string {
	if p == nil || p.MetricsPath == "" {
		return DefaultMetricsPath
	}

	return p.MetricsPath
}

func (p *PrometheusExportOptions) GetRefreshInterval() time.Duration {
	if p == nil || p.RefreshInterval == 0 {
		return DefaultRefreshInterval
	}

	return p.RefreshInterval
}

// Returns the check thresholds. Can be nil which means the defaults are used.
func (p *PrometheusExportOptions) GetCheckThresholds() *CheckThresholds {
	if p == nil {
		return nil
	}

	return p.CheckThresholds
}
