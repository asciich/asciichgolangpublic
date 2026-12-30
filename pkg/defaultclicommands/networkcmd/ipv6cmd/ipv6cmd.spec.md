# ipv6cmd specifications

These are the specifications for the [`ipv6cmd` package](README.md).

This document extends the parent specifications [defaultclicommands.spec.md](../../defaultclicommands.spec.md).

## Implementation

- The `ipv6` command provides:
    - The subcommand `is-enabled` prints `true` on a system where IPv6 is enabled, `false` otherwise.
    - The subcommand `disable` can be used to disable IPv6. `--persistent` turns IPv6 off in a persistent way so it stays disabled even after a reboot.
    - The subcommand `enable` can be used to enable IPv6 again. `--persistent` turns IPv6 on in a persistent way so it stays enabled even after a reboot.
