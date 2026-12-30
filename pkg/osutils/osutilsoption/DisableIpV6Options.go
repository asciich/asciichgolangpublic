package osutilsoption

// DisableIpV6Options are the options for the DisableIpV6 functions.
type DisableIpV6Options struct {
	// If true the change is persistent and survives reboots.
	// Otherwise IPv6 is only disabled at runtime.
	Persistent bool
}
