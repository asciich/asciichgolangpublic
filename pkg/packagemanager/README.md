# packagemanager

Handle system packages and package files for the package managers of the host.

The package manager is detected automatically (`apt-get`, `pacman` or `yay`). On Arch Linux `yay` is preferred if it is available, otherwise `pacman` is used.

## Provided functionality

* `InstallPackages`: Install packages by name or by `https` URL of a package file.
* `IsPackagesInstalled` / `IsPackageInstalled`: Check if packages are installed, also by name or by URL.
* `UpdatePackages`: Update packages by name.
* `IsPackagesUpdateAvailable` / `IsPackageUpdateAvailable`: Check if updates are available.
* `UpdateDatabase`: Update the package database/ index.

Entries containing `://` are treated as `https` URLs of package files (see the [specifications](packagemanager.spec.md) for details).

## Sub packages

* [packagemanagergeneric](packagemanagergeneric/README.md): Splits the entries into names and URLs and calls the backend for the names.
* [packageurl](packageurl/README.md): Handle `https` URLs of package files.
* [packagemangerinterfaces](packagemangerinterfaces/packagemanager.go): Interfaces of the package managers.
* [aptget](aptget/aptget.go): Implementation for `apt-get`.
* [pacman](pacman/pacman.go): Implementation for `pacman`.
* [yay](yay/pacman.go): Implementation for `yay`.

## Specifications

For specifications see [packagemanager.spec.md](packagemanager.spec.md)
