# commandexecutorshellscriptutils

Functions to read and write global variables of shell scripts using a command executor. This way the scripts of remote machines (e.g. over SSH) and containers can be handled.

The script content is transferred base64 encoded. The parsing is done locally by [genericshellscriptutils](../genericshellscriptutils/README.md), so the result is the same as with [nativeshellscriptutils](../nativeshellscriptutils/README.md).

Requirements on the target machine: `sh`, `base64`, `tr`, `cat` and `mktemp`.

The script content is passed as a command argument. Very large scripts (more than about 100 KiB) can exceed the argument size limit of the target machine.

See [shellscriptutils](../README.md) for the convenience functions, examples and the specifications.
