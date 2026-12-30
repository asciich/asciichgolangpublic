# linuxutils

Linux specific utilities.

## IPv6

* `IsIpV6Enabled` evaluates if IPv6 is enabled.
* `DisableIpV6` disables IPv6. With `Persistent` set the change survives reboots (written to `/etc/sysctl.d/99-disable-ipv6.conf`). This works on Debian derivates like raspbian and on Arch Linux.
* `EnableIpV6` enables IPv6 again. With `Persistent` set the file written by `DisableIpV6` is removed, so IPv6 stays enabled after a reboot.
    * Other files which disable IPv6 (e.g. written by hand) are not touched.
    * It fails if the running kernel has no IPv6 support (e.g. `ipv6.disable=1` on the kernel command line). This can't be changed at runtime.
* `DisableIpV6` and `EnableIpV6` require root privileges. `IsIpV6Enabled` works as a normal user.

## Implementations

* [nativelinuxutils](./nativelinuxutils/): Native golang implementation for localhost. The functions of this package delegate to it.
* [commandexecutorlinuxutils](./commandexecutorlinuxutils/): Shell command based implementation which also works on remote hosts and in containers.
* [genericlinuxutils](./genericlinuxutils/): Shared in-memory helpers.

## Examples

* [Example_IsIpV6Enabled_test.go](./Example_IsIpV6Enabled_test.go): Evaluate if IPv6 is enabled.
* [Example_DisableIpV6_test.go](./Example_DisableIpV6_test.go): Disable IPv6 (optionally persistent).
* [Example_EnableIpV6_test.go](./Example_EnableIpV6_test.go): Enable IPv6 (optionally persistent).

## Subpackages:

* [archlinuxutils](./archlinuxutils/): Arch Linux specific utilities.
* [containerdutils](./containerdutils/): containerd related utilities.
* [systemdutils](./systemdutils/): systemd related utilities.

## Specifications

For specifications see [linuxutils.spec.md](linuxutils.spec.md)
