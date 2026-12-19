package nativesmartutils

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/netutils/iputils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/commandexecutorsmartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// State of one device after the last refresh.
type deviceState struct {
	name          string
	timestamp     time.Time
	scrapeSuccess bool
	deviceOk      bool
	data          *smartutilsgeneric.SmartData
}

type metricDefinition struct {
	name  string
	help  string
	value func(state *deviceState) (float64, bool)
}

func boolToFloat(value bool) float64 {
	if value {
		return 1
	}

	return 0
}

var metricDefinitions = []metricDefinition{
	{
		name: "smart_device_ok",
		help: "1 if the device passed all SMART health checks, otherwise 0.",
		value: func(s *deviceState) (float64, bool) {
			return boolToFloat(s.deviceOk), s.scrapeSuccess
		},
	},
	{
		name: "smart_scrape_success",
		help: "1 if the last refresh of the device worked, 0 if reading or evaluating failed.",
		value: func(s *deviceState) (float64, bool) {
			return boolToFloat(s.scrapeSuccess), true
		},
	},
	{
		name: "smart_last_scrape_timestamp_seconds",
		help: "Unix time of the last refresh of the device.",
		value: func(s *deviceState) (float64, bool) {
			return float64(s.timestamp.Unix()), true
		},
	},
	{
		name: "smart_temperature_celsius",
		help: "Current temperature of the device in degrees Celsius.",
		value: func(s *deviceState) (float64, bool) {
			if s.data == nil || s.data.TemperatureCelsius == nil {
				return 0, false
			}
			return float64(*s.data.TemperatureCelsius), true
		},
	},
	{
		name: "smart_power_on_hours",
		help: "Power-on hours of the device.",
		value: func(s *deviceState) (float64, bool) {
			if s.data == nil || s.data.PowerOnHours == nil {
				return 0, false
			}
			return float64(*s.data.PowerOnHours), true
		},
	},
	{
		name: "smart_reallocated_sectors",
		help: "Reallocated sectors (ATA) or grown defects (SCSI). Not reported for NVMe.",
		value: func(s *deviceState) (float64, bool) {
			if s.data == nil || s.data.ReallocatedSectors == nil {
				return 0, false
			}
			return float64(*s.data.ReallocatedSectors), true
		},
	},
	{
		name: "smart_uncorrectable_errors",
		help: "Pending and offline uncorrectable sectors (ATA), media errors (NVMe) or uncorrected errors (SCSI).",
		value: func(s *deviceState) (float64, bool) {
			if s.data == nil || s.data.UncorrectableErrors == nil {
				return 0, false
			}
			return float64(*s.data.UncorrectableErrors), true
		},
	},
	{
		name: "smart_wear_percent",
		help: "Percentage of the lifetime used (SSDs only, if reported by the device).",
		value: func(s *deviceState) (float64, bool) {
			if s.data == nil || s.data.WearPercent == nil {
				return 0, false
			}
			return float64(*s.data.WearPercent), true
		},
	},
}

// Caches the SMART data of the devices. Scrapes only read the cache and never run smartctl.
type exporter struct {
	mutex  sync.RWMutex
	states []*deviceState

	// Returns the full paths of the devices (e.g. '/dev/sda') to refresh.
	listDevices func(ctx context.Context) ([]string, error)

	// If true devices which do not support SMART are skipped silently.
	skipUnsupported bool

	thresholds *smartutilsoptions.CheckThresholds
}

func deviceLabel(device string) string {
	return strings.TrimPrefix(device, "/dev/")
}

func escapeLabelValue(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	value = strings.ReplaceAll(value, "\n", `\n`)
	return value
}

// Reads the SMART data of all devices and replaces the cached state.
// A failing device does not affect the other devices.
func (e *exporter) refresh(ctx context.Context) error {
	logging.LogInfoByCtxf(ctx, "Refresh of the SMART data for the Prometheus export started.")

	devices, err := e.listDevices(ctx)
	if err != nil {
		return err
	}

	states := []*deviceState{}
	for _, device := range devices {
		if ctx.Err() != nil {
			return tracederrors.TracedErrorf("Refresh of the SMART data interrupted: %w", ctx.Err())
		}

		state := &deviceState{
			name:      deviceLabel(device),
			timestamp: time.Now(),
		}

		data, err := ReadSmart(ctx, device)
		if err != nil {
			if e.skipUnsupported && errors.Is(err, smartutilsgeneric.ErrSmartNotSupported) {
				logging.LogInfoByCtxf(ctx, "Skip device '%s' since it does not support SMART.", device)
				continue
			}

			logging.LogInfoByCtxf(ctx, "Reading the SMART data of device '%s' failed: %s", device, err)
			states = append(states, state)
			continue
		}

		ok, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, e.thresholds)
		if err != nil {
			logging.LogInfoByCtxf(ctx, "Evaluating the SMART data of device '%s' failed: %s", device, err)
			states = append(states, state)
			continue
		}

		state.scrapeSuccess = true
		state.deviceOk = ok
		state.data = data
		states = append(states, state)
	}

	sort.Slice(states, func(i, j int) bool {
		return states[i].name < states[j].name
	})

	e.mutex.Lock()
	e.states = states
	e.mutex.Unlock()

	logging.LogInfoByCtxf(ctx, "Refresh of the SMART data for the Prometheus export finished. '%d' devices exported.", len(states))

	return nil
}

// Renders the cached state in the Prometheus text exposition format.
func (e *exporter) render() string {
	e.mutex.RLock()
	states := e.states
	e.mutex.RUnlock()

	var sb strings.Builder

	for _, definition := range metricDefinitions {
		lines := []string{}
		for _, state := range states {
			value, ok := definition.value(state)
			if !ok {
				continue
			}

			lines = append(lines, definition.name+`{device="`+escapeLabelValue(state.name)+`"} `+strconv.FormatFloat(value, 'f', -1, 64)+"\n")
		}

		if len(lines) == 0 {
			continue
		}

		sb.WriteString("# HELP " + definition.name + " " + definition.help + "\n")
		sb.WriteString("# TYPE " + definition.name + " gauge\n")
		for _, line := range lines {
			sb.WriteString(line)
		}
	}

	return sb.String()
}

// Runs the webserver and the background refresh. Blocks until the context is cancelled.
func (e *exporter) run(ctx context.Context, options *smartutilsoptions.PrometheusExportOptions) error {
	listenAddress := options.GetListenAddress()
	err := iputils.CheckValidIP(ctx, listenAddress)
	if err != nil {
		return err
	}

	port := options.GetPort()
	if port < 1 || port > 65535 {
		return tracederrors.TracedErrorf("Invalid port '%d'. Expected a value between 1 and 65535.", port)
	}

	metricsPath := options.GetMetricsPath()
	if !strings.HasPrefix(metricsPath, "/") {
		return tracederrors.TracedErrorf("Invalid metrics path '%s'. It must start with '/'.", metricsPath)
	}

	interval := options.GetRefreshInterval()
	if interval <= 0 {
		return tracederrors.TracedErrorf("The refresh interval must be greater than 0 but is '%s'.", interval)
	}

	address := net.JoinHostPort(listenAddress, strconv.Itoa(port))

	logging.LogInfoByCtxf(ctx, "Export SMART data for Prometheus on '%s%s' started. Refresh interval is '%s'.", address, metricsPath, interval)

	// The data is read once before the first scrape is possible.
	err = e.refresh(ctx)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	mux.HandleFunc(metricsPath, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write([]byte(e.render()))
	})

	listenConfig := net.ListenConfig{}
	listener, err := listenConfig.Listen(ctx, "tcp", address)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to listen on '%s': %w", address, err)
	}

	server := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 10 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		serverErrors <- server.Serve(listener)
	}()

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logging.LogInfoByCtxf(ctx, "Export SMART data for Prometheus stopped because the context is done: %s", ctx.Err())
			return shutdownServer(ctx, server)
		case err := <-serverErrors:
			return tracederrors.TracedErrorf("The webserver on '%s' stopped unexpectedly: %w", address, err)
		case <-ticker.C:
			err := e.refresh(ctx)
			if err != nil {
				// The exporter keeps running and serves the last cached state. The next refresh is tried at the next tick.
				logging.LogInfoByCtxf(ctx, "Refresh of the SMART data failed and is retried at the next interval: %s", err)
			}
		}
	}
}

func shutdownServer(ctx context.Context, server *http.Server) error {
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	err := server.Shutdown(shutdownCtx)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to shut down the webserver: %w", err)
	}

	return nil
}

// Runs a webserver exporting the SMART data of the given devices as Prometheus metrics.
//
// Blocks until the context is cancelled. Returns nil if the cancellation is the reason it stopped.
//
// Usually root privileges are required to read the SMART data.
func ExportForPrometheus(ctx context.Context, devices []string, options *smartutilsoptions.PrometheusExportOptions) error {
	if len(devices) == 0 {
		return tracederrors.TracedError("devices is empty. Specify at least one device to export.")
	}

	uniqueDevices := []string{}
	seen := map[string]bool{}
	for _, device := range devices {
		err := commandexecutorsmartutils.CheckDevicePath(device)
		if err != nil {
			return err
		}

		if seen[device] {
			continue
		}

		seen[device] = true
		uniqueDevices = append(uniqueDevices, device)
	}

	e := &exporter{
		listDevices: func(ctx context.Context) ([]string, error) {
			return uniqueDevices, nil
		},
		skipUnsupported: false,
		thresholds:      options.GetCheckThresholds(),
	}

	return e.run(ctx, options)
}

// Same as ExportForPrometheus but all physical devices listed in /sys/block are added automatically.
//
// The device list is re-evaluated on every refresh. Devices which do not support SMART are skipped silently.
//
// Blocks until the context is cancelled. Returns nil if the cancellation is the reason it stopped.
//
// Usually root privileges are required to read the SMART data.
func ExportAllForPrometheus(ctx context.Context, options *smartutilsoptions.PrometheusExportOptions) error {
	e := &exporter{
		listDevices: func(ctx context.Context) ([]string, error) {
			names, err := ListPhysicalDeviceNames(ctx)
			if err != nil {
				return nil, err
			}

			ret := []string{}
			for _, name := range names {
				ret = append(ret, "/dev/"+name)
			}

			return ret, nil
		},
		skipUnsupported: true,
		thresholds:      options.GetCheckThresholds(),
	}

	return e.run(ctx, options)
}
