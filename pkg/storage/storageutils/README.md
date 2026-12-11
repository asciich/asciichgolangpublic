# storageutils

Package `storageutils` provides utilities for working with local storage.

## Functions

- `RunSpeedTest` - Performs a simple storage speed test by writing random data of the given size into the given file and reading it back to measure write and read speed. The test file is overwritten and deleted afterwards. Use `bytesutils.ParseSizeStringAsInt64("1GB")` to define the size in a human readable way.
- `Sync` - Flushes the OS write cache to the storage.

## Result types

- `SpeedTestResult` - Result of a storage speed test. Use `GetResultMessage` to get a human readable summary of the measured write and read speed.

## Specifications

For specifications see [storageutils.spec.md](storageutils.spec.md)
