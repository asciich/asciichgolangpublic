package synologynasutilsoptions

// Options to establish the connection to a Synology NAS.
type ConnectionOptions struct {
	// If true the TLS certificate of the NAS is not verified.
	//
	// This is needed for NAS using a self-signed certificate or a certificate not matching the IP/ hostname used to connect.
	// Be aware: Without verification the connection is vulnerable to man-in-the-middle attacks.
	//
	// Insecure mode is also enabled by setting the environment variable SYNOLOGY_NAS_INSECURE to "true".
	Insecure bool
}
