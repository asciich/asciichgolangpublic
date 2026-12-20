# nativesmartutils

Local implementation of the [smartutils](../README.md) functions:

- `ReadSmart` and `IsDeviceOk`: Use [commandexecutorsmartutils](../commandexecutorsmartutils/README.md) on the local machine, since the SMART data is only available through `smartctl`.
- `ListPhysicalDeviceNames`: Lists the physical devices in `/sys/block`.
- `ExportForPrometheus` and `ExportAllForPrometheus`: Webserver exporting the SMART data as Prometheus metrics.

Usually root privileges are required to read the SMART data.
