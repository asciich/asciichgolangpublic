package osutilsoption

// EnableIpV6Options are the options for the EnableIpV6 functions.
type EnableIpV6Options struct {
	// If true the change is persistent and survives reboots:
	// The sysctl file written by DisableIpV6 with 'Persistent' set is removed.
	// Otherwise IPv6 is only enabled at runtime.
	Persistent bool
}
