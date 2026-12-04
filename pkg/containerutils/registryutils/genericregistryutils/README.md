# genericregistryutils

The `genericregistryutils` package contains pure in-memory helpers for the [registryutils](../README.md) package.
It does no file or network IO, so there is no native or commandexecutor variant.

## Functions

- `ParseImageName`: Splits an image name into registry, repository and tag. Images without registry are hosted on Docker Hub.
- `GetRegistryBaseUrl`: Returns the base URL of a registry. Loopback hosts use `http`, all others `https`.
- `GetImageIdentifier`: Builds the image identifier, e.g. `ubuntu:26.04` for Docker Hub or `harbor.example.com/ubuntu:26.04` for a private registry.
- `ComputeManifestDigest`: Computes the digest of a manifest (sha256 of its bytes).
- `ParseAuthChallenge`: Parses the `WWW-Authenticate` header of a registry.
- `GetBearerTokenUrl`: Returns the URL to request an anonymous bearer token for a parsed challenge.
- `ParseVersionPinnedTag`: Splits a tag into prefix and version, e.g. `base-20260419.0.517065` into `base-` and `20260419.0.517065`.
- `IsVersionPinnedTag`: Checks if a tag consists of an optional prefix followed by a version.
- `GetTagToResolve`: Replaces version pinned tags without prefix by `latest`. All other tags stay unchanged.
- `CompareVersions`: Compares versions numerically, e.g. `10` is newer than `9`.
- `SortVersionPinnedTagsPreferredFirst`: Keeps only version pinned tags. Tags without prefix come first, newest version first.
- `FindNewestVersionPinnedTagByPrefix`: Finds the newest version pinned tag with exactly the given prefix.
- `FindNewestVersionPinnedTagByDigest`: Finds the newest version pinned tag with a given digest. Tags without prefix are preferred.
