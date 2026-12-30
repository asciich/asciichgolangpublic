# ipv6cmd

CLI commands to evaluate, enable and disable IPv6. They are available as `network ipv6`.

The work is done by [linuxutils](../../../osutils/linuxutils/README.md).

## Commands

* `network ipv6 is-enabled`: Prints `true` if IPv6 is enabled, `false` otherwise. No root privileges required.
* `network ipv6 enable [--persistent]`: Enables IPv6. Root privileges required.
    * Without `--persistent` IPv6 is only enabled at runtime. If `disable --persistent` was used before, IPv6 is disabled again after the next reboot.
    * With `--persistent` the file written by `disable --persistent` is removed, so IPv6 also stays enabled after a reboot.
    * Fails if the running kernel has no IPv6 support (e.g. `ipv6.disable=1` on the kernel command line).
* `network ipv6 disable [--persistent]`: Disables IPv6. Root privileges required.
    * Without `--persistent` IPv6 is only disabled at runtime.
    * With `--persistent` the change also survives a reboot.

## Specifications

For specifications see [ipv6cmd.spec.md](ipv6cmd.spec.md)
