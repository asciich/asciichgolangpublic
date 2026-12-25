package containeroptions

import (
	"runtime"
	"strings"
)

// DownloadImageOptions specifies how a container image is downloaded by
// containerimagehandler.DownloadImage.
type DownloadImageOptions struct {
	// Optional CPU architecture of the image to download, usually "amd64", "arm64" or "arm" (32bit).
	// If empty the architecture of the host running the code is used (runtime.GOARCH).
	Architecture string
}

// GetArchitectureOrDefault returns the configured architecture.
// If it is not set (or the options are nil) the architecture of the host is returned.
func (d *DownloadImageOptions) GetArchitectureOrDefault() string {
	if d != nil {
		architecture := strings.TrimSpace(d.Architecture)
		if architecture != "" {
			return architecture
		}
	}

	return runtime.GOARCH
}
