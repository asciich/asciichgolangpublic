# commandexecutorsmartutils

Reads SMART data using a command executor. This allows reading the SMART data of the local machine or of a remote machine (e.g. over SSH).

- `ReadSmart`: Runs `smartctl --json --all` and parses the output using [smartutilsgeneric](../smartutilsgeneric/README.md).
- `IsDeviceOk`: Reads the SMART data and evaluates the 5 health checks.
- `CheckDevicePath`: Validates a device path like `/dev/sda`.

`smartctl` (smartmontools) must be installed on the machine the command is executed on. Usually root privileges are required to access the devices.

See [smartutils](../README.md) for the full documentation.
