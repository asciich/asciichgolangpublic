# genericshellscriptutils

Pure in-memory functions to read, check and write global variables in the content of a shell script. No file or network access is performed.

The functions are used by [nativeshellscriptutils](../nativeshellscriptutils/README.md) and [commandexecutorshellscriptutils](../commandexecutorshellscriptutils/README.md). Only the file handling differs between them, so all implementations behave the same.

## Functions

- `ReadVariableAsString(scriptContent, varName)`: Returns the last value set to the global variable. Variables inside functions and here-documents are ignored. Returns an error wrapping `ErrVariableNotFound` if the variable is not defined.
- `VariableExists(scriptContent, varName)`: Returns `true` if the global variable is defined, otherwise `false`. Uses the same rules as `ReadVariableAsString`.
- `WriteStringVariable(scriptContent, varName, value)`: Returns the new script content and whether it was changed. Values are always written single quoted.

See [shellscriptutils](../README.md) for the convenience functions, examples and the specifications.
