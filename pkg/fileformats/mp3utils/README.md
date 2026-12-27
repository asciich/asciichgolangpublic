# mp3utils

Utilities to work with MP3 files.

## Usage

```golang
import (
    "github.com/asciich/asciichgolangpublic/pkg/fileformats/mp3utils"
)

// Modify the metadata (ID3v2 tags) of an MP3 file:
err := mp3utils.SetArtist(ctx, "/path/to/file.mp3", "Some Artist")
err = mp3utils.SetAlbum(ctx, "/path/to/file.mp3", "Some Album")
err = mp3utils.SetTitle(ctx, "/path/to/file.mp3", "Some Title")
err = mp3utils.SetTrackNumber(ctx, "/path/to/file.mp3", 3)

// Read the metadata of an MP3 file:
metadata, err := mp3utils.GetMetadata(ctx, "/path/to/file.mp3")
// metadata.Artist, metadata.Album, metadata.Title, metadata.TrackNumber and metadata.TotalTracks
```

All `Set...` functions are idempotent. A file which already contains the wanted value is not modified. All other tags and the audio data are preserved.

`GetMetadata` only reads the file and never modifies it. A value which is not set is returned as empty string or `0`. The track number `3/10` is returned as `TrackNumber` 3 and `TotalTracks` 10.

## Implementations

- The convenience functions of `mp3utils` and `nativemp3utils` use the [`bogem/id3v2`](https://github.com/bogem/id3v2) library. No external tools are required.
- `commandexecutormp3utils` uses the `mid3v2` command line tool of the Python package [mutagen](https://mutagen.readthedocs.io). It must be installed on the machine behind the command executor (e.g. `sudo apt install python3-mutagen`, `sudo pacman -S python-mutagen` or `pip install mutagen`). It works with every command executor, including remote hosts.
    - The `id3v2` command line tool (id3lib) is not used since it does not support ID3v2.4 and UTF-8 text frames. It would drop the frames it does not understand.

## Command line

```bash
asciichgolangpublic files mp3 set-artist <mp3-path> <artist>
asciichgolangpublic files mp3 set-album <mp3-path> <album>
asciichgolangpublic files mp3 set-title <mp3-path> <title>
asciichgolangpublic files mp3 set-track-number <mp3-path> <track-number>
asciichgolangpublic files mp3 list-metadata <mp3-path>
```

`list-metadata` prints one `key: value` line per value to stdout:

```
artist: Some Artist
album: Some Album
title: Some Title
track-number: 3
total-tracks: 10
```

A value which is not set is printed as `key:` without a value.

## Tests

The tests which use the `mid3v2` tool are skipped in the Github CI. This applies to the `commandexecutormp3utils` implementations. All other tests, including the native implementation and the tests of invalid input, run in every CI.

## Examples

- [Example_setartist_test.go](Example_setartist_test.go)
- [Example_setalbum_test.go](Example_setalbum_test.go)
- [Example_settitle_test.go](Example_settitle_test.go)
- [Example_settracknumber_test.go](Example_settracknumber_test.go)
- [Example_getmetadata_test.go](Example_getmetadata_test.go)

## Specifications

For specifications see [mp3utils.spec.md](mp3utils.spec.md)
