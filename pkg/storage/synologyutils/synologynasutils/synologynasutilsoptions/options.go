package synologynasutilsoptions

const (
	// Session type of the DSM desktop. Accepted for accounts which are administrators.
	SessionCore = "Core"

	// Session type of File Station. Accepted for accounts which are not administrators.
	SessionFileStation = "FileStation"
)

// Options to establish the connection to a Synology NAS.
type ConnectionOptions struct {
	// If true the TLS certificate of the NAS is not verified.
	//
	// This is needed for NAS using a self-signed certificate or a certificate not matching the IP/ hostname used to connect.
	// Be aware: Without verification the connection is vulnerable to man-in-the-middle attacks.
	//
	// Insecure mode is also enabled by setting the environment variable SYNOLOGY_NAS_INSECURE to "true".
	Insecure bool

	// Session type used to log in: SessionCore or SessionFileStation (case-insensitive).
	//
	// If empty the session type is detected automatically: SessionCore is tried first.
	// If the NAS rejects it with the error code 402 (permission denied) SessionFileStation is tried.
	// Each rejected attempt is logged by the NAS as failed sign-in. Set the session type to avoid it.
	//
	// A set session type is never replaced by another one.
	//
	// If empty the environment variable SYNOLOGY_NAS_SESSION is used. The option has precedence over the environment variable.
	Session string
}
