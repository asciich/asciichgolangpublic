# synologynascmd specifications

These are the specifications for the [`synologynascmd` package](README.md).

This document extends the parent specifications [defaultclicommands.spec.md](../../../defaultclicommands.spec.md).

## Implementation

- The commands in this package only orchestrate the functions of the [`synologynasutils`](../../../../storage/synologyutils/synologynasutils/README.md) package.
- The connection is configured using the env vars `SYNOLOGY_NAS_USERNAME`, `SYNOLOGY_NAS_PASSWORD`, `SYNOLOGY_NAS_HOST`, `SYNOLOGY_NAS_INSECURE` and `SYNOLOGY_NAS_SESSION`.
- The persistent connection flags are defined on the `nas` command in `flags.go` and inherited by all subcommands. Do not define them again in a subcommand.
    - `--insecure` skips the TLS certificate verification. It is an alternative to the env var `SYNOLOGY_NAS_INSECURE=true`.
    - `--session` sets the session type used to log in (`Core` or `FileStation`). It is an alternative to the env var `SYNOLOGY_NAS_SESSION`. If not set the library detects the session type automatically.
    - **Every** command connecting to the NAS, including all future ones, must use `getConnectionOptions(cmd)` and hand the options to the `synologynasutils` function.
    - Every new connection flag must be added to the test checking the inheritance of the connection flags.
- Every new subcommand must be added to the list of subcommand names in the test.
- The `nas` command must implement the subcommands:
    - `get-version` to print the currently running version of the NAS to stdout.
    - `get-model-name` to print the model name to stdout.
    - `get-serial-number` to print the serial number to stdout.
    - `get-server-name` to print the server name (host name) to stdout.
    - `get-uptime-seconds` to print the seconds since the last boot to stdout as whole number.
    - `get-available-version` to print the version of the available update to stdout.
        - If no update is available nothing is printed to stdout and the exit code is 0.
    - `is-update-available` to print `true` or `false` to stdout.
        - Nothing else is printed to stdout. Logs must not end up on stdout.
        - The exit code is 0 for `true` and `false`. It is not 0 if the check failed.
    - All commands printing a value print only the value to stdout, so the output can be used in scripts.
