package smartutils_test

import (
	"context"
	"errors"
	"os"
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/commandexecutorsmartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/nativesmartutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils/smartutilsoptions"
)

type smartutilsImplementation struct {
	Name       string
	ReadSmart  func(ctx context.Context, device string) (*smartutilsgeneric.SmartData, error)
	IsDeviceOk func(ctx context.Context, device string, thresholds *smartutilsoptions.CheckThresholds) (bool, error)
}

func getSmartutilsImplementations() []smartutilsImplementation {
	return []smartutilsImplementation{
		{
			Name:       "convenience",
			ReadSmart:  smartutils.ReadSmart,
			IsDeviceOk: smartutils.IsDeviceOk,
		},
		{
			Name:       "native",
			ReadSmart:  nativesmartutils.ReadSmart,
			IsDeviceOk: nativesmartutils.IsDeviceOk,
		},
		{
			Name: "commandexecutor_exec",
			ReadSmart: func(ctx context.Context, device string) (*smartutilsgeneric.SmartData, error) {
				return commandexecutorsmartutils.ReadSmart(ctx, commandexecutorexecoo.Exec(), device)
			},
			IsDeviceOk: func(ctx context.Context, device string, thresholds *smartutilsoptions.CheckThresholds) (bool, error) {
				return commandexecutorsmartutils.IsDeviceOk(ctx, commandexecutorexecoo.Exec(), device, thresholds)
			},
		},
	}
}

func Test_ReadSmart_InvalidDevice(t *testing.T) {
	ctx := context.Background()

	for _, impl := range getSmartutilsImplementations() {
		t.Run(impl.Name+"_empty device", func(t *testing.T) {
			data, err := impl.ReadSmart(ctx, "")
			require.Error(t, err)
			require.Nil(t, data)
		})

		t.Run(impl.Name+"_device without full path", func(t *testing.T) {
			data, err := impl.ReadSmart(ctx, "sda")
			require.Error(t, err)
			require.Nil(t, data)
		})

		t.Run(impl.Name+"_device with path traversal", func(t *testing.T) {
			data, err := impl.ReadSmart(ctx, "/dev/../etc/passwd")
			require.Error(t, err)
			require.Nil(t, data)
		})
	}
}

func Test_ReadSmart_NotExistingDevice(t *testing.T) {
	ctx := context.Background()

	for _, impl := range getSmartutilsImplementations() {
		t.Run(impl.Name, func(t *testing.T) {
			data, err := impl.ReadSmart(ctx, "/dev/doesnotexist")
			require.Error(t, err)
			require.Nil(t, data)
			require.False(t, errors.Is(err, smartutils.ErrSmartNotSupported))
		})
	}
}

func Test_IsDeviceOk_NotExistingDevice(t *testing.T) {
	ctx := context.Background()

	for _, impl := range getSmartutilsImplementations() {
		t.Run(impl.Name, func(t *testing.T) {
			ok, err := impl.IsDeviceOk(ctx, "/dev/doesnotexist", nil)
			require.Error(t, err)
			require.False(t, ok)
		})
	}
}

func Test_ListPhysicalDeviceNames(t *testing.T) {
	ctx := context.Background()

	_, err := os.Stat("/sys/block")
	if err != nil {
		t.Skip("/sys/block is not available on this system.")
	}

	t.Run("names are sorted", func(t *testing.T) {
		names, err := smartutils.ListPhysicalDeviceNames(ctx)
		require.NoError(t, err)
		require.True(t, sort.StringsAreSorted(names))
	})

	t.Run("convenience and native return the same", func(t *testing.T) {
		expected, err := nativesmartutils.ListPhysicalDeviceNames(ctx)
		require.NoError(t, err)

		names, err := smartutils.ListPhysicalDeviceNames(ctx)
		require.NoError(t, err)
		require.EqualValues(t, expected, names)
	})
}
