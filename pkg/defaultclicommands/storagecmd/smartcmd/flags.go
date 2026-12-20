package smartcmd

import (
	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

// Adds the flags for the check thresholds.
//
// A threshold is only handed to the library if its flag is set.
// This way the defaults of the library are used for all other thresholds.
func addCheckThresholdFlags(cmd *cobra.Command) {
	cmd.Flags().Int64("max-reallocated-sectors", smartutilsoptions.DefaultMaxReallocatedSectors, "Maximum of ATA reallocated sectors / SCSI grown defects. The check fails if the value is greater.")
	cmd.Flags().Int64("max-uncorrectable-errors", smartutilsoptions.DefaultMaxUncorrectableErrors, "Maximum of uncorrectable errors (ATA pending + offline uncorrectable, NVMe media errors, SCSI uncorrected errors). The check fails if the value is greater.")
	cmd.Flags().Int("min-available-spare-percent", 0, "Minimum of the NVMe available spare in percent. The check fails if the value is lower. If not set the threshold reported by the device is used.")
	cmd.Flags().Int("max-wear-percent", smartutilsoptions.DefaultMaxWearPercent, "Maximum of the used lifetime in percent (NVMe percentage used, SSD wear). The check fails if the value is greater.")
	cmd.Flags().Int("max-temperature-celsius", smartutilsoptions.DefaultMaxTemperatureCelsius, "Maximum temperature in degrees Celsius. The check fails if the value is greater.")
}

// Returns the check thresholds of the flags added by addCheckThresholdFlags.
// Thresholds whose flag is not set stay nil which means the default is used.
func getCheckThresholds(cmd *cobra.Command) *smartutilsoptions.CheckThresholds {
	ret := &smartutilsoptions.CheckThresholds{}

	flags := cmd.Flags()

	if flags.Changed("max-reallocated-sectors") {
		value := mustutils.Must(flags.GetInt64("max-reallocated-sectors"))
		ret.MaxReallocatedSectors = &value
	}

	if flags.Changed("max-uncorrectable-errors") {
		value := mustutils.Must(flags.GetInt64("max-uncorrectable-errors"))
		ret.MaxUncorrectableErrors = &value
	}

	if flags.Changed("min-available-spare-percent") {
		value := mustutils.Must(flags.GetInt("min-available-spare-percent"))
		ret.MinAvailableSparePercent = &value
	}

	if flags.Changed("max-wear-percent") {
		value := mustutils.Must(flags.GetInt("max-wear-percent"))
		ret.MaxWearPercent = &value
	}

	if flags.Changed("max-temperature-celsius") {
		value := mustutils.Must(flags.GetInt("max-temperature-celsius"))
		ret.MaxTemperatureCelsius = &value
	}

	return ret
}

// Adds the flags of the Prometheus exporter including the check thresholds.
func addPrometheusExportFlags(cmd *cobra.Command) {
	cmd.Flags().String("listen-address", smartutilsoptions.DefaultListenAddress, "IP address to listen on.")
	cmd.Flags().Int("port", smartutilsoptions.DefaultPort, "Port to listen on.")
	cmd.Flags().String("metrics-path", smartutilsoptions.DefaultMetricsPath, "Path of the metrics endpoint. Must start with '/'.")
	cmd.Flags().Duration("refresh-interval", smartutilsoptions.DefaultRefreshInterval, "Interval of the background refresh of the SMART data, e.g. '30s' or '10m'.")

	addCheckThresholdFlags(cmd)
}

// Returns the options of the flags added by addPrometheusExportFlags.
func getPrometheusExportOptions(cmd *cobra.Command) *smartutilsoptions.PrometheusExportOptions {
	flags := cmd.Flags()

	return &smartutilsoptions.PrometheusExportOptions{
		ListenAddress:   mustutils.Must(flags.GetString("listen-address")),
		Port:            mustutils.Must(flags.GetInt("port")),
		MetricsPath:     mustutils.Must(flags.GetString("metrics-path")),
		RefreshInterval: mustutils.Must(flags.GetDuration("refresh-interval")),
		CheckThresholds: getCheckThresholds(cmd),
	}
}
