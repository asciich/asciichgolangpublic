package osutils

import (
	"context"
	"runtime"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// GetCPUArchitecture returns the CPU architecture of the local machine.
//
// The architecture is evaluated natively using the Go runtime, no external command is executed.
// The returned values are the same as the ones returned by the commandexecutor implementations
// (which evaluate 'uname -m'):
//   - "amd64"
//   - "arm64"
//
// For any other architecture an error is returned.
//
// Read-only: No root privileges are required.
func GetCPUArchitecture(ctx context.Context) (string, error) {
	var arch string
	switch runtime.GOARCH {
	case "amd64":
		arch = "amd64"
	case "arm64":
		arch = "arm64"
	default:
		return "", tracederrors.TracedErrorf("Unsupported CPU architecture '%s' to evaluate arch of 'localhost'.", runtime.GOARCH)
	}

	logging.LogInfoByCtxf(ctx, "CPU architecture of 'localhost' is '%s'.", arch)

	return arch, nil
}
