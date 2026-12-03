# packageurl

Handle `https` URLs of package files.

An entry containing `://` is a package URL. Everything else is a package name. Only `https` URLs are supported. The file name of the URL determines the package name and the version (see the [specifications](../packagemanager.spec.md) for details).

## Provided functionality

* `IsURL`: Returns true if the given entry is a URL.
* `Split`: Splits a list of entries into package names and URLs.
* `Validate`: Validates a package URL.
* `FileName`: Returns the file name part of the URL.
