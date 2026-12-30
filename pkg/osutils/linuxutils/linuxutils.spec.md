# linuxutils specifications

These are the specifications for the [`linuxutils` package](README.md).

This document extends the parent specifications [osutils.spec.md](../osutils.spec.md).

## Implementation

- The `DisableIpV6(ctx context.Context, options *osutilsoption.DisableIpV6Options) (error)` can be used to deactivate IPv6.
    - The `DisableIpV6Options` provide a `Persistent` bool to make the change persistent so it survives reboots.
    - Must be implemented for both Debian derivates like raspbian and arch linux.
- The `EnableIpV6(ctx context.Context, options *osutilsoption.EnableIpV6Options) (error)` can be used to activate IPv6 again.
    - The `EnableIpV6Options` provide a `Persistent` bool to make the change persistent so it survives reboots. The persistent configuration written by `DisableIpV6` is removed.
    - Must be implemented for both Debian derivates like raspbian and arch linux.
- The `IsIpV6Enabled(ctx context.Context) (bool, error)` can be used to evaluate if IPv6 is enabled.
