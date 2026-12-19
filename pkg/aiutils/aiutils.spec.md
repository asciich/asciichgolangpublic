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

  ```
  ----------
  path: <path>
  date: <date>
  ----- <path> start -----
  <content>
  ----- <path> end -----
  ```

- `<path>` is the path as given by the caller. For files found in a directory it is the directory path joined with the relative file path.
- The `date` is the time the function was called, formatted as RFC 3339. It is the same for all files in one call.
- `<content>` is the file content. If it does not end with a newline, one is added so the end line starts on its own line.
- All lines are separated by `\n`.

#### Errors

- `sourcePaths` is empty or nil: error.
- A source path is an empty string or doesn't exist: error.
- A directory contains no files: error.
- A file can't be read: error.

#### Example

`a.txt` contains `hello world`.
`b.txt` contains `this is the content of b.txt`.

`ConcatFilesToKnowledgeFile(ctx, []string{"a.txt", "b.txt"})` returns:

```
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
```

### `ExtractKnowledgeFileToFiles(ctx context.Context, knowledge string) ([]string, error)`

The opposite of `ConcatFilesToKnowledgeFile`: takes a string in the knowledge file format and writes every file in it back to the path given in its block. It returns the paths of the files in the order of the blocks.

- `knowledge` is parsed into blocks using the block format of `ConcatFilesToKnowledgeFile`.
- Lines are separated by `\n`. Other line endings (e.g. CRLF) are not supported.
- For each block:
  - The file is written to `<path>` exactly as given in the block. The path is not changed, resolved or rebased.
  - `<content>` is everything between the line after the `start` line and the start of the `end` line. The extracted file therefore always ends with a newline, unless the block body is empty. An empty body results in an empty file.
  - `ExtractKnowledgeFileToFiles(ConcatFilesToKnowledgeFile(x))` restores the exact bytes of every file in `x` which ends with a newline. A file without a trailing newline gets one, because `ConcatFilesToKnowledgeFile` doesn't record whether the newline was there.
  - Missing parent directories are created.
  - An existing file at `<path>` is overwritten. A file which already has the desired content is not written again (idempotent). It is still part of the returned paths.
- The `date` line is required, but its value is ignored. It is not used as the modification time.
- The **end line** of a block is the first line after the `start` line that is exactly `----- <path> end -----`. Content that contains such a line can't be represented and is not supported. Other lines which look like a block (e.g. `----------` or `path: ...`) are plain content.
- Text before the first block, between blocks and after the last block is ignored if it consists only of whitespace. Any other text outside a block is an error.
- The whole input is parsed and validated **before** anything is written. If validation fails, no file is written or changed, and the returned slice is empty.
- If writing fails midway, the function stops and returns the error. Files that were already written are not rolled back. The returned slice contains the paths handled so far.
- `ctx` is checked before every file. If it is cancelled, the function stops with an error wrapping `ctx.Err()` (so `errors.Is(err, context.Canceled)` works). The returned slice contains the paths handled so far.
- Logging:
  - A "started" and a "finished" message is logged. The finished message contains the number of files.
  - A written file is logged as a change. A file which already has the desired content is logged as info.

#### Errors

- `knowledge` is empty or contains no block: error. A string which only consists of whitespace contains no block.
- A block is malformed: error. A block is malformed if:
  - the `path:`, `date:` or `start` line is missing or in the wrong order.
  - the path in the `start` line differs from the path in the `path:` line.
  - the `end` line is missing, or its path differs from the `path:` line.
  - the input ends before the block is complete.
- Text which is not whitespace exists outside of a block: error.
- A `<path>` is an empty string: error.
- The same `<path>` appears in more than one block: error. Paths are compared after `filepath.Clean`, so `a.txt` and `./a.txt` count as the same.
- A `<path>` exists and is a directory: error.
- An existing file can't be read, a parent directory can't be created or a file can't be written: error.
- `ctx` is cancelled: error.

#### Example

`ExtractKnowledgeFileToFiles(ctx, knowledge)` with the following `knowledge`:

```
----------
path: docs/a.txt
date: 2026-12-18T11:49:00+01:00
----- docs/a.txt start -----
hello world
----- docs/a.txt end -----
----------
path: docs/sub/b.txt
date: 2026-12-18T11:49:00+01:00
----- docs/sub/b.txt start -----
this is the content of b.txt
----- docs/sub/b.txt end -----
```

- creates `docs/` and `docs/sub/` if they don't exist.
- writes `docs/a.txt` with the content `hello world\n`.
- writes `docs/sub/b.txt` with the content `this is the content of b.txt\n`.
- returns `[]string{"docs/a.txt", "docs/sub/b.txt"}`.
