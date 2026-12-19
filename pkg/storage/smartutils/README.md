# smartutils

Check the health of physical storage devices using SMART data and export it as Prometheus metrics.

`smartctl` (smartmontools) is required and root privileges are usually needed to access the devices.

## Usage

```golang
import (
    "github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
)

ok, err := smartutils.IsDeviceOk(ctx, "/dev/sda", nil)
```

## Examples

- [Example_IsDeviceOk_test.go](Example_IsDeviceOk_test.go)
- [Example_ReadSmart_test.go](Example_ReadSmart_test.go)
- [Example_ListPhysicalDeviceNames_test.go](Example_ListPhysicalDeviceNames_test.go)
- [Example_ExportForPrometheus_test.go](Example_ExportForPrometheus_test.go)
- [Example_ExportAllForPrometheus_test.go](Example_ExportAllForPrometheus_test.go)

## Sub packages

- [smartutilsoptions](smartutilsoptions/README.md): Options of the functions.
- [smartutilsgeneric](smartutilsgeneric/README.md): SMART data struct, parsing of the `smartctl` output and the health evaluation.
- [commandexecutorsmartutils](commandexecutorsmartutils/README.md): Reads SMART data using a command executor (local or remote).
- [nativesmartutils](nativesmartutils/README.md): Local implementation including the Prometheus exporter.

## Specifications

For specifications see [smartutils.spec.md](smartutils.spec.md)
