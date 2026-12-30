# osutils

OperatingSystem related implementations.

## Examples

* [Example_which_test.go](./Example_which_test.go): Example usage of the `Which` function to find executables in PATH.
* [Example_whichall_test.go](./Example_whichall_test.go): Example usage of the `WhichAll` function to find all occurrences of executables in PATH.

## Subpackages:

* [linuxutils](./linuxutils/): Linux-specific utilities.
    * [archlinuxutils](./linuxutils/archlinuxutils/): Arch Linux specific utilities.
* [osutilsoption](./osutilsoption/): Options structs used by the `osutils` packages.
* [unixfilepermissionsutils](./unixfilepermissionsutils/): Convert human readable file permissions (also known as mode) into values and back.

## Specifications

For specifications see [osutils.spec.md](osutils.spec.md)
