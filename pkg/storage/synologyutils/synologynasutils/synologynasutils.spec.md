# synologynasutils specifications

These are the specifications for the [`synologynasutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The env vars `SYNOLOGY_NAS_USERNAME` and `SYNOLOGY_NAS_PASSWORD` are used to establish a connection.
- The env var `SYNOLOGY_NAS_HOST` can be used to specify the synology NAS IP or hostname to connect to.
- The env var `SYNOLOGY_NAS_INSECURE` can be set to `true` to skip the TLS certificate verification.
    - Equivalent to the option `Insecure` of `synologynasutilsoptions.ConnectionOptions`.
    - Insecure mode is enabled if the option or the env var is `true`.
    - An empty env var means `false`. A value which is not a boolean is an error.
    - A warning is logged whenever the verification is skipped.
    - If the certificate verification fails while insecure mode is off, the error explains how to enable insecure mode.
- Every function which connects to the NAS takes the `*synologynasutilsoptions.ConnectionOptions` as last parameter. The options can be `nil`.
- The `GetVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error)` reads the currently running version and returns it as string. 
- The connection is established using the Synology DSM Web API:
    - `SYNOLOGY_NAS_HOST` is parsed using `urlsutils`. Defaults are scheme `https`, port `5001` and host `diskstation`.
    - Credentials are sent in the request body and are never logged.
    - The session opened for a function call is closed again when the function returns.
    - The login uses the session type `FileStation`. The DSM desktop session type `Core` is rejected with the error code `402` for accounts which are not administrators. This way a dedicated non-admin user can be used.
