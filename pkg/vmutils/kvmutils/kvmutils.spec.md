# kvmutils specifications

These are the specifications for the [`kvmutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- Naming:
    - Instead of `poolName` use `storagePoolName` as variable name to be more explicit.
    - Use `NewKvmHypervisor` instead of `NewKVMHypervisor` as it's more readable.
    - Prefer `delete` over `remove`:
        - Use `DeleteVM` instead of `RemoveVM`. This implies as well to use `KvmDeleteVmOptions` instead of `KvmRemoveVmOptions`.
