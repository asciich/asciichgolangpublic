# synologynascmd specifications

These are the specifications for the [`synologynascmd` package](README.md).

This document extends the parent specifications [defaultclicommands.spec.md](../../../defaultclicommands.spec.md).

## Implementation

- The commands in this package only orchestrate the functions of the [`synologynasutils`](../../../../storage/synologyutils/synologynasutils/README.md) package.
- The connection is configured using the env vars `SYNOLOGY_NAS_USERNAME`, `SYNOLOGY_NAS_PASSWORD`, `SYNOLOGY_NAS_HOST` and `SYNOLOGY_NAS_INSECURE`.
- The persistent flag `--insecure` is defined on the `nas` command and skips the TLS certificate verification.
    - It is an alternative to the env var `SYNOLOGY_NAS_INSECURE=true`.
    - It is defined once in `flags.go` and inherited by all subcommands. Do not define it again in a subcommand.
    - **Every** command connecting to the NAS, including all future ones, must use `getConnectionOptions(cmd)` and hand the options to the `synologynasutils` function.
- The `nas` command must implement the subcommands:
    - `get-version` to print the currently running version of the NAS to stdout.
