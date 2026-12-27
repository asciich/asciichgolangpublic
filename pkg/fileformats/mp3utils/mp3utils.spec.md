# mp3utils specifications

These are the specifications for the [`mp3utils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The metadata is stored as ID3v2 text frames:
    - Artist: `TPE1`
    - Album: `TALB`
    - Title: `TIT2`
    - Track number: `TRCK`
- The following functions modify the metadata of an MP3 file:
    - `SetArtist(ctx context.Context, path string, artist string) error`
    - `SetAlbum(ctx context.Context, path string, album string) error`
    - `SetTitle(ctx context.Context, path string, title string) error`
    - `SetTrackNumber(ctx context.Context, path string, track int) error`
- Common rules:
    - The `path` must not be empty and must end with `.mp3` (case insensitive). This protects other file types from being modified by accident.
    - The file at `path` must exist and be a regular file. A not existing file is never created.
    - `artist`, `album` and `title` must not be empty.
    - `track` must be greater than or equal to `1`.
    - All other tags and the audio data are preserved.
    - The functions are idempotent. If the wanted value is already set the file is not modified and only an info message is logged. A change is logged using `logging.LogChanged...`.
    - The parameter validation is shared by all implementations (`genericmp3utils`).
    - No root privileges are required.
- `SetTrackNumber` preserves an already existing total number of tracks: the track number `3/10` becomes `4/10` for `track` 4. The track number `3/10` is not changed for `track` 3.
- The `nativemp3utils` implementation uses the `bogem/id3v2` library and needs no external tools.
- The `commandexecutormp3utils` implementation uses the `mid3v2` command line tool (Python package `mutagen`) which must be installed on the target machine.
    - The existence of the file is checked using `sh` and the output `yes` or `no`, not using an exit code.
    - The current values are read using `mid3v2 --list` and written using `mid3v2 --<frame id> <value>`.
    - The `id3v2` command line tool (id3lib) must not be used. It does not support ID3v2.4 and UTF-8 text frames. It does not see the existing values and drops all frames it does not understand.
- The convenience functions of `mp3utils` delegate to `nativemp3utils`.

### GetMetadata

- `GetMetadata(ctx context.Context, path string) (*Metadata, error)` reads the metadata of an MP3 file.
- The `Metadata` struct is defined in `genericmp3utils` and is available as the type alias `mp3utils.Metadata`. It contains:
    - `Artist`, `Album` and `Title` as `string`.
    - `TrackNumber` and `TotalTracks` as `int`.
- A value which is not set is returned as empty string or `0`. A file without tags returns an empty `Metadata` and no error.
- The text of the track number frame `TRCK` is split at `/`: `3/10` returns `TrackNumber` 3 and `TotalTracks` 10. A part which is empty, not a number or smaller than `1` is returned as `0`.
- The file is only read and never modified.
- The `path` rules of the `Set...` functions apply: the `path` must end with `.mp3` and the file must exist and be a regular file. An invalid `path` returns an error and a `nil` `Metadata`.
- The creation of `Metadata` out of the frame texts (`genericmp3utils.NewMetadata`) is shared by all implementations so they return the same result.
- The `nativemp3utils` implementation opens the file read-only and parses it using `bogem/id3v2`.
- The `commandexecutormp3utils` implementation reads the values using `mid3v2 --list`.
- No root privileges are required.

## CLI

- The functions are exposed as:
    - `files mp3 set-artist|set-album|set-title|set-track-number <mp3-path> <value>`
    - `files mp3 list-metadata <mp3-path>`
- `list-metadata` prints the result of `GetMetadata` to stdout using `Metadata.FormatAsText()`: one `key: value` line per value in the order `artist`, `album`, `title`, `track-number` and `total-tracks`. A value which is not set is printed as `key:` without a trailing space.
- The commands live in the `mp3cmd` package and only wire the library functions.
