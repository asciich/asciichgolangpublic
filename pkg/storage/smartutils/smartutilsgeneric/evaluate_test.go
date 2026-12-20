package smartutilsgeneric_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

func ptr[T any](value T) *T {
	return &value
}

func healthyAtaData() *smartutilsgeneric.SmartData {
	return &smartutilsgeneric.SmartData{
		Device:              "/dev/sda",
		Protocol:            smartutilsgeneric.ProtocolATA,
		OverallHealthPassed: true,
		TemperatureCelsius:  ptr(35),
		ReallocatedSectors:  ptr(int64(0)),
		UncorrectableErrors: ptr(int64(0)),
		WearPercent:         ptr(5),
	}
}

func healthyNvmeData() *smartutilsgeneric.SmartData {
	return &smartutilsgeneric.SmartData{
		Device:                         "/dev/nvme0n1",
		Protocol:                       smartutilsgeneric.ProtocolNVMe,
		OverallHealthPassed:            true,
		TemperatureCelsius:             ptr(40),
		AvailableSparePercent:          ptr(100),
		AvailableSpareThresholdPercent: ptr(10),
		UncorrectableErrors:            ptr(int64(0)),
		WearPercent:                    ptr(3),
	}
}

func Test_EvaluateHealth_NilData(t *testing.T) {
	passed, failed, err := smartutilsgeneric.EvaluateHealth(context.Background(), nil, nil)
	require.Error(t, err)
	require.False(t, passed)
	require.Nil(t, failed)
}

func Test_EvaluateHealth_Healthy(t *testing.T) {
	ctx := context.Background()

	t.Run("ata with nil thresholds", func(t *testing.T) {
		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, healthyAtaData(), nil)
		require.NoError(t, err)
		require.True(t, passed)
		require.Empty(t, failed)
	})

	t.Run("nvme with empty thresholds", func(t *testing.T) {
		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, healthyNvmeData(), &smartutilsoptions.CheckThresholds{})
		require.NoError(t, err)
		require.True(t, passed)
		require.Empty(t, failed)
	})

	t.Run("values which are not reported are skipped", func(t *testing.T) {
		data := &smartutilsgeneric.SmartData{
			Device:              "/dev/sdb",
			Protocol:            smartutilsgeneric.ProtocolATA,
			OverallHealthPassed: true,
		}

		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.True(t, passed)
		require.Empty(t, failed)
	})
}

func Test_EvaluateHealth_Check1_OverallHealth(t *testing.T) {
	data := healthyAtaData()
	data.OverallHealthPassed = false

	passed, failed, err := smartutilsgeneric.EvaluateHealth(context.Background(), data, nil)
	require.NoError(t, err)
	require.False(t, passed)
	require.Len(t, failed, 1)
}

func Test_EvaluateHealth_Check2_BadMedia(t *testing.T) {
	ctx := context.Background()

	t.Run("reallocated sectors at the default maximum pass", func(t *testing.T) {
		data := healthyAtaData()
		data.ReallocatedSectors = ptr(int64(10))

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.True(t, passed)
	})

	t.Run("reallocated sectors above the default maximum fail", func(t *testing.T) {
		data := healthyAtaData()
		data.ReallocatedSectors = ptr(int64(11))

		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.False(t, passed)
		require.Len(t, failed, 1)
	})

	t.Run("custom maximum of 0 is respected", func(t *testing.T) {
		data := healthyAtaData()
		data.ReallocatedSectors = ptr(int64(1))

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, &smartutilsoptions.CheckThresholds{
			MaxReallocatedSectors: ptr(int64(0)),
		})
		require.NoError(t, err)
		require.False(t, passed)
	})

	t.Run("nvme available spare below the device threshold fails", func(t *testing.T) {
		data := healthyNvmeData()
		data.AvailableSparePercent = ptr(9)

		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.False(t, passed)
		require.Len(t, failed, 1)
	})

	t.Run("nvme available spare equal to the device threshold passes", func(t *testing.T) {
		data := healthyNvmeData()
		data.AvailableSparePercent = ptr(10)

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.True(t, passed)
	})

	t.Run("nvme available spare with custom minimum", func(t *testing.T) {
		data := healthyNvmeData()
		data.AvailableSparePercent = ptr(50)

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, &smartutilsoptions.CheckThresholds{
			MinAvailableSparePercent: ptr(60),
		})
		require.NoError(t, err)
		require.False(t, passed)
	})
}

func Test_EvaluateHealth_Check3_UncorrectableErrors(t *testing.T) {
	ctx := context.Background()

	t.Run("a single uncorrectable error fails by default", func(t *testing.T) {
		data := healthyAtaData()
		data.UncorrectableErrors = ptr(int64(1))

		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.False(t, passed)
		require.Len(t, failed, 1)
	})

	t.Run("custom maximum allows some errors", func(t *testing.T) {
		data := healthyAtaData()
		data.UncorrectableErrors = ptr(int64(5))

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, &smartutilsoptions.CheckThresholds{
			MaxUncorrectableErrors: ptr(int64(5)),
		})
		require.NoError(t, err)
		require.True(t, passed)
	})
}

func Test_EvaluateHealth_Check4_Wear(t *testing.T) {
	ctx := context.Background()

	t.Run("wear at the default maximum passes", func(t *testing.T) {
		data := healthyNvmeData()
		data.WearPercent = ptr(95)

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.True(t, passed)
	})

	t.Run("wear above the default maximum fails", func(t *testing.T) {
		data := healthyNvmeData()
		data.WearPercent = ptr(96)

		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.False(t, passed)
		require.Len(t, failed, 1)
	})

	t.Run("custom maximum", func(t *testing.T) {
		data := healthyNvmeData()
		data.WearPercent = ptr(50)

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, &smartutilsoptions.CheckThresholds{
			MaxWearPercent: ptr(40),
		})
		require.NoError(t, err)
		require.False(t, passed)
	})
}

func Test_EvaluateHealth_Check5_Temperature(t *testing.T) {
	ctx := context.Background()

	t.Run("temperature at the default maximum passes", func(t *testing.T) {
		data := healthyAtaData()
		data.TemperatureCelsius = ptr(70)

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.True(t, passed)
	})

	t.Run("temperature above the default maximum fails", func(t *testing.T) {
		data := healthyAtaData()
		data.TemperatureCelsius = ptr(71)

		passed, failed, err := smartutilsgeneric.EvaluateHealth(ctx, data, nil)
		require.NoError(t, err)
		require.False(t, passed)
		require.Len(t, failed, 1)
	})

	t.Run("custom maximum", func(t *testing.T) {
		data := healthyAtaData()
		data.TemperatureCelsius = ptr(50)

		passed, _, err := smartutilsgeneric.EvaluateHealth(ctx, data, &smartutilsoptions.CheckThresholds{
			MaxTemperatureCelsius: ptr(45),
		})
		require.NoError(t, err)
		require.False(t, passed)
	})
}

func Test_EvaluateHealth_MultipleFailedChecks(t *testing.T) {
	data := healthyAtaData()
	data.OverallHealthPassed = false
	data.ReallocatedSectors = ptr(int64(500))
	data.UncorrectableErrors = ptr(int64(2))
	data.WearPercent = ptr(99)
	data.TemperatureCelsius = ptr(80)

	passed, failed, err := smartutilsgeneric.EvaluateHealth(context.Background(), data, nil)
	require.NoError(t, err)
	require.False(t, passed)
	require.Len(t, failed, 5)
}
