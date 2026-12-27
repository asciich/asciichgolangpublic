# synologynascmd

Commands to work with a Synology NAS / Disk Station.

The commands only orchestrate the functions of the [synologynasutils](../../../../storage/synologyutils/synologynasutils/README.md) package.

## Configuration

The connection is configured using environment variables:

| Environment variable | Required | Description |
|---|---|---|
| `SYNOLOGY_NAS_USERNAME` | yes | Username used to log in. |
| `SYNOLOGY_NAS_PASSWORD` | yes | Password used to log in. |
| `SYNOLOGY_NAS_HOST` | no | IP, hostname or URL of the NAS. Missing scheme defaults to `https`, missing port to `5001` and a missing host to `diskstation`. |
| `SYNOLOGY_NAS_INSECURE` | no | Set to `true` to skip the TLS certificate verification. Same as the flag `--insecure`. |
| `SYNOLOGY_NAS_SESSION` | no | Session type used to log in: `Core` or `FileStation`. Same as the flag `--session`. |

## Flags

Flags of the `nas` command which are inherited by all subcommands:

- `--insecure`: Skip the TLS certificate verification. Needed for a NAS with a self-signed certificate or a certificate not matching the IP/ hostname used to connect. Be aware this makes the connection vulnerable to man-in-the-middle attacks.
- `--session`: Session type used to log in. `Core` is accepted for administrators, `FileStation` for accounts which are not administrators. If not set `Core` is tried first and `FileStation` if `Core` is rejected with the error code `402`. Every rejected attempt is logged by the NAS as failed sign-in, so set the session type for jobs which run often.

## Commands

### `nas get-version`

Prints the currently running version of the NAS to stdout.

```bash
export SYNOLOGY_NAS_USERNAME=admin
export SYNOLOGY_NAS_PASSWORD=secret
export SYNOLOGY_NAS_HOST=192.168.1.10

asciichgolangpublic storage synology nas get-version --insecure
```

Pin the session type to skip the detection:

```bash
asciichgolangpublic storage synology nas get-version --insecure --session Core
```

### `nas get-available-version`

Prints the version of the available update to stdout. If no update is available nothing is printed.

```bash
asciichgolangpublic storage synology nas get-available-version --insecure
```

### `nas is-update-available`

Prints `true` to stdout if an update is available and `false` otherwise. Nothing else is printed to stdout, so the output can be used in scripts.

```bash
if [ "$(asciichgolangpublic storage synology nas is-update-available --insecure)" = "true" ]; then
    echo "Update available"
fi
```

Checking for updates requires an account with administrator privileges.

## Specifications

For specifications see [synologynascmd.spec.md](synologynascmd.spec.md)
