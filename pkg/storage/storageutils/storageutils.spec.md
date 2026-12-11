# storageutils specifications

These are the specifications for the [`storageutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- `RunSpeedTest` directly uses `os.Create(path)` and `os.Open(path)` to avoid additional wrapper/logic overhead in this performance critical code path. This is an explicit exception to the general rule to use the [`nativefiles`](../../filesutils/nativefiles/README.md) package instead.
