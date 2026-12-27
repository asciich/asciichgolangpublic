# synologynasutils

Utils to work with synology NAS/ Disk Stations.

The functions talk to the Synology DSM Web API. The implementation is provided by the [nativesynologynasutils](nativesynologynasutils/README.md) package. The convenience functions of this package delegate to it. The options are defined in [synologynasutilsoptions](synologynasutilsoptions/README.md).

## Configuration

The connection is configured using environment variables:

| Environment variable | Required | Description |
|---|---|---|
| `SYNOLOGY_NAS_USERNAME` | yes | Username used to log in. |
| `SYNOLOGY_NAS_PASSWORD` | yes | Password used to log in. |
| `SYNOLOGY_NAS_HOST` | no | IP, hostname or URL of the NAS. Missing scheme defaults to `https`, missing port to `5001` and a missing host to `diskstation`. |
| `SYNOLOGY_NAS_INSECURE` | no | Set to `true` to skip the TLS certificate verification. Needed for a self-signed certificate or a certificate not matching the IP/ hostname used. Equivalent to `ConnectionOptions.Insecure`. |
| `SYNOLOGY_NAS_SESSION` | no | Session type used to log in: `Core` or `FileStation`. If not set it is detected automatically. Equivalent to `ConnectionOptions.Session`. |

Skipping the TLS certificate verification makes the connection vulnerable to man-in-the-middle attacks. Only use it in networks you trust.

### Session type

DSM accepts different session types depending on the account:

| Session type | Accepted for |
|---|---|
| `Core` | Administrators |
| `FileStation` | Accounts which are not administrators |

If no session type is set `Core` is tried first. If the NAS rejects it with the error code `402` (permission denied) `FileStation` is tried. Any other error stops immediately.

The NAS logs the rejected attempt as failed sign-in. For jobs which run often set the session type to avoid it. A set session type is never replaced by another one.

## Functions

| Function | Returns | Account |
|---|---|---|
| `GetVersionAsString` | The currently running version, e.g. `DSM 7.2.1-69057 Update 5`. | any |
| `GetModelName` | The model name, e.g. `DS920+`. | any |
| `GetSerialNumber` | The serial number. | any |
| `GetUptimeSeconds` | The seconds since the last boot (`int64`). | any |
| `GetServerName` | The server name (host name), e.g. `DiskStation`. | administrator (expected) |
| `GetAvailableVersionAsString` | The version of the available update. An empty string if no update is available. | administrator |
| `IsUpdateAvailable` | `true` if an update is available. | administrator |

"any" means an account which is not an administrator is sufficient.

Failed API calls return the numeric DSM error code together with a readable description.

## Usage

```golang
import (
    "context"

    "github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
    "github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

func printInfos(ctx context.Context) error {
    options := &synologynasutilsoptions.ConnectionOptions{
        Insecure: true, // Only needed for self-signed certificates. Can also be set using SYNOLOGY_NAS_INSECURE=true
        Session:  synologynasutilsoptions.SessionCore, // Optional. Can also be set using SYNOLOGY_NAS_SESSION=Core
    }

    version, err := synologynasutils.GetVersionAsString(ctx, options)
    if err != nil {
        return err
    }

    println(version)

    uptimeSeconds, err := synologynasutils.GetUptimeSeconds(ctx, options)
    if err != nil {
        return err
    }

    println("Uptime in seconds:", uptimeSeconds)

    updateAvailable, err := synologynasutils.IsUpdateAvailable(ctx, options)
    if err != nil {
        return err
    }

    if updateAvailable {
        availableVersion, err := synologynasutils.GetAvailableVersionAsString(ctx, options)
        if err != nil {
            return err
        }

        println("Update available:", availableVersion)
    }

    return nil
}
```

## Examples

- [Example_GetVersionAsString_test.go](Example_GetVersionAsString_test.go)
- [Example_GetAvailableVersionAsString_test.go](Example_GetAvailableVersionAsString_test.go)
- [Example_IsUpdateAvailable_test.go](Example_IsUpdateAvailable_test.go)
- [Example_GetServerName_test.go](Example_GetServerName_test.go)
- [Example_GetSerialNumber_test.go](Example_GetSerialNumber_test.go)
- [Example_GetModelName_test.go](Example_GetModelName_test.go)
- [Example_GetUptimeSeconds_test.go](Example_GetUptimeSeconds_test.go)

## Specifications

For specifications see [synologynasutils.spec.md](synologynasutils.spec.md)
