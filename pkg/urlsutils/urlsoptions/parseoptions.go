package urlsoptions

// ParseOptions controls the defaults used by urlsutils.ParseUrl.
//
// A zero value means "not set": the corresponding default is never added.
type ParseOptions struct {
	// DefaultScheme is used if the input has no scheme, e.g. "https".
	DefaultScheme string

	// DefaultHost is used if the input has no hostname, e.g. "localhost".
	DefaultHost string

	// DefaultPort is used if the resulting URL has no port, e.g. 8443.
	// Valid range is 1-65535. 0 means no default port.
	DefaultPort int
}
