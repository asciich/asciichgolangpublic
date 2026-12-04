# nativeregistryutils

The `nativeregistryutils` package is the native Go implementation of the [registryutils](../README.md) package.
It talks to the registries using the [httputils](../../../httputils/README.md) package:

- Docker Hub: Using the Docker Hub API.
- Private registries: Using the registry HTTP API v2. They are accessed anonymously.
  If the registry answers with `401 Unauthorized` and a bearer challenge, an anonymous token is requested and used (e.g. public Harbor projects).
  Repositories requiring credentials are not supported yet.

## Functions

- `GetNewestVersionPinnedImageIdentifier`: Returns the newest version pinned image identifier. A prefix of the tag like `base-` is preserved.
