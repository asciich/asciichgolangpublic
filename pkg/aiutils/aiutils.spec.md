# aiutils specifications

These are the specifications for the [`aiutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

### `ConcatFilesToKnowledgeFile(ctx context.Context, sourcePaths []string) (string, error)`

Concatenates files into one string, so it can be pasted into an LLM as knowledge.

- Each entry in `sourcePaths` is either:
  - a **file**: it is included.
  - a **directory**: all files in it are listed recursively and included (using `nativefiles.ListFiles`).
- Files are included in the order of `sourcePaths`. Files found in a directory are sorted alphabetically.
- A file that is reached more than once is included only once.
- Every file is written as one block:

path:


- `<path>` is the path as given by the caller. For files found in a directory it is the directory path joined with the relative file path.
- The `date` is the time the function was called. It is the same for all files in one call.

### Errors

- `sourcePaths` is empty or nil: error.
- A source path is an empty string or doesn't exist: error.
- A directory contains no files: error.
- A file can't be read: error.

### Example

`a.txt` contains `hello world`.
`b.txt` contains `this is the content of b.txt`.

`ConcatFilesToKnowledgeFile(ctx, []string{"a.txt", "b.txt"})` returns:

  ----------
  path: a.txt
  date: 2026-12-18T11:49:00+01:00
  ----- a.txt start -----
  hello world
  ----- a.txt end -----
  ----------
  path: b.txt
  date: 2026-12-18T11:49:00+01:00
  ----- b.txt start -----
  this is the content of b.txt
  ----- b.txt end -----
