# commandexecutor specifications

These are the specifications for the [`commandexecutor` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The `commandexecutor` package provides the base interfaces and implementations for executing commands on local and remote systems.
- Multiple implementations are provided:
    - [`commandexecutorgeneric`](commandexecutorgeneric/README.md): Generic command executor functionality.
    - [`commandexecutorexec`](commandexecutorexec/README.md): Execute commands using Go's exec package.
    - [`commandexecutorbash`](commandexecutorbash/README.md): Execute commands using bash shell.
    - [`commandexecutorpowershell`](commandexecutorpowershell/README.md): Execute commands using PowerShell.
- Object-oriented wrappers are provided with the `oo` suffix:
    - [`commandexecutorexecoo`](commandexecutorexecoo/README.md)
    - [`commandexecutorbashoo`](commandexecutorbashoo/README.md)
    - [`commandexecutorpowershelloo`](commandexecutorpowershelloo/README.md)
- The [`commandexecutorinterfaces`](commandexecutorinterfaces/README.md) package defines the core interfaces.

## Error handling

- A command which can not be started (e.g. the executable is not found or is not executable) returns an error which names the command and wraps the original error of the operating system.
    - The error must not be a follow-up error caused by already closed pipes (e.g. `read |0: file already closed`) which hides the real reason.
    - This applies to `RunCommand`, `RunCommandAndGetStdoutAsIoReadCloser` and `RunCommandAndGetStdinAsIoWriteCloser` of [`commandexecutorexec`](commandexecutorexec/README.md) and therefore to [`commandexecutorexecoo`](commandexecutorexecoo/README.md).
    - All implementations report a command which does not exist as an error, see `Test_CommandNotFound`.

## Security

- Calling exec with unchecked user input leads to security issues.
- To avoid exec calls on the local machine, set the environment variable:
    ```bash
    export ASCIICHGOLANGPUBLIC_AVOID_EXEC=1
    ```

## Tests

- All implementations should be tested to ensure they behave consistently.
- Use the patterns described in [AGENTS.md](/AGENTS.md) for cross-implementation testing.
