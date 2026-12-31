package nativedocker

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/osutils"
)

// GetCPUArchitecture returns the CPU architecture of the local machine.
//
// The native docker implementation only works on localhost,
// so the architecture is evaluated using osutils.GetCPUArchitecture.
//
// Read-only: No root privileges are required.
func (d *Docker) GetCPUArchitecture(ctx context.Context) (string, error) {
	return osutils.GetCPUArchitecture(ctx)
}
