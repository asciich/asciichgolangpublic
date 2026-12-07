# operateheadscaleuserscmd specifications

These are the specifications for the [`operateheadscaleuserscmd` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The `list` CLI command lists all users alphabetically sorted.
    - With the `--wide` flag it shows the node details as table:
        - `ID`
        - `Name`
        - `Username`
        - `Email`
        - `Created`
    - The table is ordered alphabetically by `Name`.