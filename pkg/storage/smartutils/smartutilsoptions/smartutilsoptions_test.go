package smartutilsoptions_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

func Test_CheckThresholds_Defaults(t *testing.T) {
	check := func(t *testing.T, thresholds *smartutilsoptions.CheckThresholds) {
		require.EqualValues(t, 10, thresholds.GetMaxReallocatedSectors())
		require.EqualValues(t, 0, thresholds.GetMaxUncorrectableErrors())
		require.EqualValues(t, 95, thresholds.GetMaxWearPercent())
		require.EqualValues(t, 70, thresholds.GetMaxTemperatureCelsius())

		_, isSet := thresholds.GetMinAvailableSparePercent()
		require.False(t, isSet)
	}

	t.Run("nil", func(t *testing.T) {
		var thresholds *smartutilsoptions.CheckThresholds
		check(t, thresholds)
	})

	t.Run("empty", func(t *testing.T) {
		check(t, &smartutilsoptions.CheckThresholds{})
	})
}

func Test_CheckThresholds_ExplicitZeroIsNotDefault(t *testing.T) {
	zero64 := int64(0)
	zero := 0

	thresholds := &smartutilsoptions.CheckThresholds{
		MaxReallocatedSectors:    &zero64,
		MaxUncorrectableErrors:   &zero64,
		MinAvailableSparePercent: &zero,
		MaxWearPercent:           &zero,
		MaxTemperatureCelsius:    &zero,
	}

	require.EqualValues(t, 0, thresholds.GetMaxReallocatedSectors())
	require.EqualValues(t, 0, thresholds.GetMaxUncorrectableErrors())
	require.EqualValues(t, 0, thresholds.GetMaxWearPercent())
	require.EqualValues(t, 0, thresholds.GetMaxTemperatureCelsius())

	minSpare, isSet := thresholds.GetMinAvailableSparePercent()
	require.True(t, isSet)
	require.EqualValues(t, 0, minSpare)
}

func Test_PrometheusExportOptions_Defaults(t *testing.T) {
	check := func(t *testing.T, options *smartutilsoptions.PrometheusExportOptions) {
		require.EqualValues(t, "0.0.0.0", options.GetListenAddress())
		require.EqualValues(t, 9633, options.GetPort())
		require.EqualValues(t, "/metrics", options.GetMetricsPath())
		require.EqualValues(t, 10*time.Minute, options.GetRefreshInterval())
		require.Nil(t, options.GetCheckThresholds())
	}

	t.Run("nil", func(t *testing.T) {
		var options *smartutilsoptions.PrometheusExportOptions
		check(t, options)
	})

	t.Run("empty", func(t *testing.T) {
		check(t, &smartutilsoptions.PrometheusExportOptions{})
	})
}

func Test_PrometheusExportOptions_ExplicitValues(t *testing.T) {
	thresholds := &smartutilsoptions.CheckThresholds{}

	options := &smartutilsoptions.PrometheusExportOptions{
		ListenAddress:   "127.0.0.1",
		Port:            1234,
		MetricsPath:     "/smart",
		RefreshInterval: time.Minute,
		CheckThresholds: thresholds,
	}

	require.EqualValues(t, "127.0.0.1", options.GetListenAddress())
	require.EqualValues(t, 1234, options.GetPort())
	require.EqualValues(t, "/smart", options.GetMetricsPath())
	require.EqualValues(t, time.Minute, options.GetRefreshInterval())
	require.Same(t, thresholds, options.GetCheckThresholds())
}
