package hostreconciler

import "context"

// GetIPv6Enabled lets fakeSource (defined in hostreconciler_internals_test.go) implement the Source interface.
// The IPv6 state is never configured by the fakeSource, so IPv6 is left untouched.
func (f *fakeSource) GetIPv6Enabled(ctx context.Context) (*bool, error) {
	return nil, nil
}
