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

## Flags

Flags of the `nas` command which are inherited by all subcommands:

- `--insecure`: Skip the TLS certificate verification. Needed for a NAS with a self-signed certificate or a certificate not matching the IP/ hostname used to connect. Be aware this makes the connection vulnerable to man-in-the-middle attacks.

## Commands

### `nas get-version`

Prints the currently running version of the NAS to stdout.

```bash
export SYNOLOGY_NAS_USERNAME=admin
export SYNOLOGY_NAS_PASSWORD=secret
export SYNOLOGY_NAS_HOST=192.168.1.10

asciichgolangpublic storage synology nas get-version --insecure
```

## Specifications

For specifications see [synologynascmd.spec.md](synologynascmd.spec.md)
