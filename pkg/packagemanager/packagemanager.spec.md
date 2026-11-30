# packagemanager specifications

These are the specifications for the [`packagemanager` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Package URLs

- `InstallPackages`, `IsPackagesInstalled` and `IsPackageInstalled` accept package names and package URLs in the same list.
- An entry containing `://` is a package URL. Everything else is a package name.
- Only `https` URLs are supported:
    - No credentials and no whitespace in the URL.
    - The path ends with a file name that only contains letters, digits and `.`, `_`, `+`, `~`, `-`. It does not start with `-`.
    - The file name ends with `.deb` (`apt-get`) or `.pkg.tar[.<compression>]` (`pacman`/`yay`).
- The file type must match the package manager of the host (`apt-get`: `.deb`, `pacman`/`yay`: `.pkg.tar.*`). Otherwise an error is returned.
- All URLs are validated before anything is changed.
- `UpdatePackages`, `IsPackageUpdateAvailable` and `IsPackagesUpdateAvailable` do not support URLs and return an error.
- The option `UpdatePackage` has no effect on URL entries.

## Idempotency

- The package name and version are read from the file name:
    - `.deb`: `<name>_<version>_<architecture>.deb`
    - Arch Linux: `<name>-<pkgver>-<pkgrel>-<architecture>.pkg.tar.*`
- The installed version is read with `dpkg-query` (`apt-get`) or `pacman -Q` (`pacman`/`yay`).
- A URL package counts as installed if the installed version equals the version of the file. The epoch is ignored.
- Nothing is downloaded if the package is already installed in this version.
- If the file name does not follow the convention, the file is downloaded and inspected (`dpkg-deb -f` or `pacman -Qip`). This happens on every check and install call.

## Installation

- Packages given by name are installed first (existing behavior), then the URLs in the given order.
- The file is downloaded into a temporary directory (`mktemp -d`) which is removed afterwards.
- The download uses `curl` if available, otherwise `wget`. If none is installed, an error is returned.
    - `curl`: `--proto =https --proto-redir =https`, so redirects to other schemes are refused.
    - `wget`: `--https-only`. A redirect to `http` is not strictly refused.
    - The download timeout is 15 minutes.
- `.deb`: `apt-get install -y --allow-downgrades <file>` with `DEBIAN_FRONTEND=noninteractive`, so dependencies are resolved by `apt-get`.
- Arch Linux: `pacman -U --noconfirm <file>`, also if `yay` is available.
- The options `UseSudo` and `Force` are applied as for packages given by name. `UpdateDatabaseFirst` refreshes the package database before the first package file is installed, only if at least one file has to be installed.
- The version of the URL is the desired one. A different installed version, also a newer one, is replaced.
- The integrity of the downloaded file is not verified.

## Implementation

- The URL logic is in the package `packageurl`. The backends (`aptget`, `pacman`, `yay`) are not changed.
- `packagemanagergeneric` splits the entries into names and URLs and calls the backend for the names.
- All commands are run through the given `CommandExecutor`, so the same code works on localhost and inside containers. The download also happens on the target system.
