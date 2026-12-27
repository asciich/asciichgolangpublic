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
- The env var `SYNOLOGY_NAS_SESSION` pins the session type used to log in.
    - Equivalent to the option `Session` of `synologynasutilsoptions.ConnectionOptions`. The option has precedence over the env var.
    - Valid values are `Core` and `FileStation` (case-insensitive). Any other value is an error which is returned before the first request.
    - A pinned session type is never replaced by another one.
- If no session type is pinned it is detected automatically:
    - `Core` is tried first. It is accepted for administrators.
    - If the NAS rejects it with the error code `402` (permission denied) `FileStation` is tried. It is accepted for accounts which are not administrators.
    - Every other error code stops immediately without trying another session type, e.g. `400` (wrong password) or `401` (account disabled).
    - The session type which worked is logged and also used for the logout.
    - Every rejected attempt is logged by the NAS as failed sign-in. The log message of the fallback names the way to pin the session type.
- Every function which connects to the NAS takes the `*synologynasutilsoptions.ConnectionOptions` as last parameter. The options can be `nil`.
- The `GetVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error)` reads the currently running version and returns it as string. 
- The `GetAvailableVersionAsString(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (string, error)` returns the version of the available update as string.
    - If no update is available an empty string and no error is returned.
    - If the NAS reports an available update without a version an error is returned.
- The `IsUpdateAvailable(ctx context.Context, options *synologynasutilsoptions.ConnectionOptions) (bool, error)` returns `true` if an update is available and `false` otherwise.
- The update check uses the DSM API `SYNO.Core.Upgrade.Server` with the method `check`.
    - This API requires an account with administrator privileges. Without them the NAS answers with the error code `105`, which is returned as error.
- The system information functions return the value as reported by the NAS:
    - `GetModelName(ctx, options) (string, error)` returns the model name, e.g. `DS920+`.
    - `GetSerialNumber(ctx, options) (string, error)` returns the serial number. The serial number is never logged.
    - `GetUptimeSeconds(ctx, options) (int64, error)` returns the seconds since the last boot.
        - A missing, negative or non-numeric uptime is an error. An uptime of `0` is valid.
    - `GetServerName(ctx, options) (string, error)` returns the server name (host name), e.g. `DiskStation`.
    - An empty or missing value is an error. It is never returned as empty string.
- `GetModelName`, `GetSerialNumber`, `GetUptimeSeconds` and `GetVersionAsString` use the DSM API `SYNO.DSM.Info` with the method `getinfo`.
    - This API is readable by accounts which are not administrators.
    - One call of a function opens one session and reads the API once.
- `GetServerName` uses the DSM API `SYNO.Core.Network` with the method `get`.
    - This API is expected to require an account with administrator privileges. Without them the NAS answers with the error code `105`, which is returned as error.
- An unsuccessful API call is returned as error containing the numeric error code and a readable description of it.
    - Unknown codes are described as unknown, the numeric code is still part of the message.
- The connection is established using the Synology DSM Web API:
    - `SYNOLOGY_NAS_HOST` is parsed using `urlsutils`. Defaults are scheme `https`, port `5001` and host `diskstation`.
    - Credentials are sent in the request body and are never logged.
    - The session opened for a function call is closed again when the function returns.
