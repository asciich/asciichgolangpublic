# smartutils specifications

These are the specifications for the [`smartutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Purpose

Check the health of physical storage devices using SMART data and export it as Prometheus metrics.

## Requirements

- Uses `smartctl` (smartmontools) with JSON output (`--json`).
- `smartctl` returns a non-zero exit code bitmask when a disk has problems. The JSON output must still be parsed in that case. Only treat it as an error if no valid JSON was returned.
- Needs sufficient privileges to access the devices (usually root).
- Supports ATA, NVMe and SCSI devices. The protocol is detected from the `smartctl` output.
- Device names are given as full paths, e.g. `/dev/sda` or `/dev/nvme0n1`.

## Errors

- `ErrSmartNotSupported`: the device does not provide SMART data (e.g. virtual disks, many USB sticks).

## Options

### `CheckThresholds` ([smartutilsoptions](smartutilsoptions/README.md))

Used by `IsDeviceOk`. All fields are pointers, so "not set" (use default) can be told apart from an explicit `0`.
If the options are `nil` or empty, the defaults below are used.

| Field | Meaning | Default |
|---|---|---|
| `MaxReallocatedSectors` | ATA reallocated sectors / SCSI grown defects. Fails if the value is greater. | `10` |
| `MaxUncorrectableErrors` | ATA pending + offline uncorrectable / NVMe media errors / SCSI uncorrected errors. Fails if the value is greater. | `0` |
| `MinAvailableSparePercent` | NVMe available spare. Fails if the value is lower. | Threshold reported by the device |
| `MaxWearPercent` | NVMe percentage used / SSD wear. Fails if the value is greater. | `95` |
| `MaxTemperatureCelsius` | Fails if the current temperature is greater. | `70` |

The overall health check (check 1) is always active and not configurable.

### `PrometheusExportOptions` ([smartutilsoptions](smartutilsoptions/README.md))

Used by `ExportForPrometheus` and `ExportAllForPrometheus`. If the options are `nil` or empty, the defaults below are used.

| Field | Meaning | Default |
|---|---|---|
| `ListenAddress` | IP address to bind to | `0.0.0.0` |
| `Port` | Port to listen on | `9633` |
| `MetricsPath` | Path of the metrics endpoint | `/metrics` |
| `RefreshInterval` | Interval of the background refresh | `10m` |
| `CheckThresholds` | Thresholds used for `smart_device_ok` | see above |

## Implementation

- `IsDeviceOk(ctx context.Context, device string, thresholds *smartutilsoptions.CheckThresholds) (bool, error)`
  Checks if a device is healthy based on its SMART values. It evaluates the following 5 checks for ATA, NVMe and SCSI:
  1. Overall health status
     - ATA: `smart_status.passed`.
     - NVMe: `critical_warning == 0`.
     - SCSI: SMART Health Status `OK`.
  2. Bad or replaced media
     - ATA: reallocated sector count (ID 5).
     - NVMe: available spare.
     - SCSI: grown defect list.
  3. Uncorrectable errors
     - ATA: current pending sectors (ID 197) + offline uncorrectable (ID 198).
     - NVMe: media errors.
     - SCSI: total uncorrected read, write and verify errors.
  4. Wear / remaining life
     - ATA: SSD wear indicators.
     - NVMe: percentage used.
     - SCSI: percentage used endurance indicator.
     - Skipped if the device does not report it.
  5. Temperature
     - Current drive temperature.
  
  Return values:
  - `(true, nil)`: all checks passed.
  - `(false, nil)`: the device did not pass at least one check.
  - `(false, err)`: an evaluation error happened (e.g. `smartctl` missing, no permission, `ErrSmartNotSupported`).
  
  If `thresholds` is `nil` or empty, the defaults are used.

- `ReadSmart(ctx context.Context, device string) (*smartutilsgeneric.SmartData, error)`
  Reads all SMART data of the given device and returns it as a struct. The struct contains the protocol (ATA, NVMe or SCSI) and the values needed for the 5 checks above. It also contains common values like model, serial number and power-on hours.

- `ExportForPrometheus(ctx context.Context, devices []string, options *smartutilsoptions.PrometheusExportOptions) error`
  Runs a webserver exporting the SMART data of all given devices as Prometheus metrics.
  - Blocks until `ctx` is cancelled.
  - Address, port, path and refresh interval are configurable (see options).
  - Reads the data once at startup, then refreshes it in the background every `RefreshInterval` (default 10 minutes).
  - Scrapes do not trigger `smartctl`. They always return the cached values from the last refresh.
  - A failed read for one device must not affect the other devices.

- `ExportAllForPrometheus(ctx context.Context, options *smartutilsoptions.PrometheusExportOptions) error`
  Same as `ExportForPrometheus`, but discovers the devices automatically.
  - Devices are discovered by listing `/sys/block`.
  - Only physical devices are used. An entry counts as physical if `/sys/block/<name>/device` exists. This automatically excludes `loop*`, `ram*`, `zram*`, `dm-*`, `md*` and similar. Partitions are not listed in `/sys/block`.
  - The device path is `/dev/<name>`.
  - The list is re-evaluated on every refresh, so hot-plugged devices are picked up.
  - Devices that return `ErrSmartNotSupported` are skipped silently.

- `ListPhysicalDeviceNames(ctx context.Context) ([]string, error)`
  Returns the sorted names (e.g. `nvme0n1`, `sda`) of the physical devices listed in `/sys/block`. Used by `ExportAllForPrometheus`.

## Prometheus Metrics

All metrics have the label `device` (e.g. `device="sda"`).

| Metric | Description |
|---|---|
| `smart_device_ok` | `1` if `IsDeviceOk` returned true, otherwise `0` |
| `smart_scrape_success` | `1` if the last refresh of the device worked, `0` if reading or evaluating failed |
| `smart_last_scrape_timestamp_seconds` | Unix time of the last refresh |
| `smart_temperature_celsius` | Current temperature |
| `smart_power_on_hours` | Power-on hours |
| `smart_reallocated_sectors` | Reallocated sectors / grown defects (not reported for NVMe) |
| `smart_uncorrectable_errors` | Pending + uncorrectable errors / NVMe media errors |
| `smart_wear_percent` | Percentage used / SSD wear (only if reported) |

If a refresh fails for a device:
- `smart_scrape_success` is set to `0`.
- `smart_last_scrape_timestamp_seconds` still shows the time of the failed refresh.
- The other metrics of that device are removed, so no stale values stay visible.
