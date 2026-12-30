# ipv6cmd

CLI commands to evaluate and disable IPv6. They are available as `network ipv6`.

The work is done by [linuxutils](../../../osutils/linuxutils/README.md).

## Commands

* `network ipv6 is-enabled`: Prints `true` if IPv6 is enabled, `false` otherwise. No root privileges required.
* `network ipv6 disable [--persistent]`: Disables IPv6. Root privileges required.
    * Without `--persistent` IPv6 is only disabled at runtime.
    * With `--persistent` the change also survives a reboot.

## Specifications

For specifications see [ipv6cmd.spec.md](ipv6cmd.spec.md)
