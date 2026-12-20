package nativesmartutils

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const sysBlockPath = "/sys/block"

// Returns the sorted names (e.g. 'nvme0n1' and 'sda') of the physical devices listed in /sys/block.
//
// An entry counts as physical if '/sys/block/<name>/device' exists.
// This excludes loop, ram, zram, dm and md devices. Partitions are not listed in /sys/block.
func ListPhysicalDeviceNames(ctx context.Context) ([]string, error) {
	logging.LogInfoByCtxf(ctx, "List physical device names in '%s' started.", sysBlockPath)

	entries, err := os.ReadDir(sysBlockPath)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to list '%s': %w", sysBlockPath, err)
	}

	ret := []string{}
	for _, entry := range entries {
		devicePath := filepath.Join(sysBlockPath, entry.Name(), "device")

		_, err := os.Stat(devicePath)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				// Virtual devices like loop or dm have no 'device' entry.
				continue
			}

			return nil, tracederrors.TracedErrorf("Unable to check '%s': %w", devicePath, err)
		}

		ret = append(ret, entry.Name())
	}

	sort.Strings(ret)

	logging.LogInfoByCtxf(ctx, "List physical device names in '%s' finished. Found '%d' physical devices.", sysBlockPath, len(ret))

	return ret, nil
}
