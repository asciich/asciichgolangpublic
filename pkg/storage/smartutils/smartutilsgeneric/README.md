# smartutilsgeneric

In-memory helpers of the [smartutils](../README.md) package (no I/O):

- `SmartData`: Protocol independent SMART values of a device.
- `ParseSmartctlJson`: Converts the JSON output of `smartctl --json` into `SmartData`.
- `EvaluateHealth`: Runs the 5 health checks using the thresholds of [smartutilsoptions](../smartutilsoptions/README.md).
- `ErrSmartNotSupported`: Returned if a device does not provide SMART data.
