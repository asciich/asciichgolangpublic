# shellscriptutils specifications

These are the specifications for the [`shellscriptutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- Key value like handling:
    - Ignores variables inside functions.
    - The `ReadVariableAsString(ctx context.Context, scriptPath string, varName string) (string, error)` reads the shell script `scriptPath` and returns the value set to the variable `varName`. This way global variables can be read out of a shell script.
        - If the variable is defined multiple times (so overwritten already on startup) read the last value.
    - The `VariableExists(ctx context.Context, scriptPath string, varName string) (bool, error)` returns `true` if the variable `varName` is defined in the global scope of the shell script `scriptPath`, otherwise `false`.
        - A variable with an empty value (`FOO=`) exists.
        - Variables which are only defined inside functions do not exist.
        - The script is never changed.
    - The `WriteStringVariable(ctx context.Context, scriptPath string, varName string, value string) error` sets the string value of the variable.
        - If the variable does not exist append it to the global variable declaration on top of the script.
        - If the variable is defined multiple times (so overwritten already on startup) overwrite the last value.

## Decisions for open design choices

- Reading:
    - A variable which is not defined in the global scope returns an error wrapping `ErrVariableNotFound`.
    - The value is returned as written in the script. No variable expansion and no command substitution is performed (`FOO="$HOME/bin"` returns `$HOME/bin`).
    - Supported are unquoted, single quoted and double quoted values, the prefixes `export` and `readonly`, indentation and trailing comments.
    - Only one assignment per line and single line values are supported.
    - Lines inside function bodies (`name() { ... }` and `function name { ... }`) and inside here-documents are ignored.
- Existence check:
    - `VariableExists` uses the same rules as reading. What `ReadVariableAsString` finds, `VariableExists` reports as existing.
    - A variable which is not defined is not an error. It returns `false`.
    - A missing or unreadable script returns an error and not `false`.
    - A definition whose value can not be parsed (e.g. an unterminated quote) returns an error, the same as `ReadVariableAsString`.
- Writing:
    - The new value is always written single quoted, so the shell never expands it. A single quote inside the value is written as `'\''`.
    - An existing definition keeps its indentation, its `export` / `readonly` prefix and its trailing comment.
    - A new variable is inserted after the last assignment of the header block of the script. If there is no assignment yet it is inserted after the shebang and the leading comment block (or after `set ...` lines).
    - If the variable already has the requested value the script is not touched.
    - Values containing a line break are rejected.
- Variable names must match `[A-Za-z_][A-Za-z0-9_]*`. Otherwise an error wrapping `ErrInvalidVariableName` is returned.
- Root privileges are not required. The functions work with the permissions of the executing user.
