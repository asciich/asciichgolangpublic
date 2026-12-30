package hostreconciler

import "context"

// GetDisableIPv6 lets fakeSource (defined in hostreconciler_internals_test.go) implement the Source interface.
// IPv6 is never disabled by the fakeSource.
func (f *fakeSource) GetDisableIPv6(ctx context.Context) (bool, error) {
	return false, nil
}
