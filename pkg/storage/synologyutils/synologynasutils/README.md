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

Skipping the TLS certificate verification makes the connection vulnerable to man-in-the-middle attacks. Only use it in networks you trust.

## Usage

```golang
import (
    "context"

    "github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils"
    "github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

func printVersion(ctx context.Context) error {
    version, err := synologynasutils.GetVersionAsString(ctx, &synologynasutilsoptions.ConnectionOptions{
        Insecure: true, // Only needed for self-signed certificates. Can also be set using SYNOLOGY_NAS_INSECURE=true
    })
    if err != nil {
        return err
    }

    println(version)

    return nil
}
```

## Examples

- [Example_GetVersionAsString_test.go](Example_GetVersionAsString_test.go)

## Specifications

For specifications see [synologynasutils.spec.md](synologynasutils.spec.md)
