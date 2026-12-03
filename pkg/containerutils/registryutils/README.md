# registryutils

The `registryutils` package works with container registries.

Docker Hub and private registries implementing the registry HTTP API v2 (e.g. Harbor) are supported.
Private registries are accessed anonymously. This includes registries handing out anonymous bearer tokens, like public Harbor projects.
Repositories requiring credentials are not supported yet.

## Functions

- `GetNewestVersionPinnedImageIdentifier`: Returns the newest version pinned image identifier.
    - `ubuntu`, `ubuntu:latest` and `ubuntu:24.10` return the newest release, e.g. `ubuntu:26.04`.
    - A tag with prefix keeps its prefix: `archlinux:base-20260419.0.517065` returns the newest `archlinux:base-<version>`, e.g. `archlinux:base-20261129.0.632636`.
    - The numbers of a version can be separated by dots or underscores, e.g. the timestamp tag `20261203_230241`.
    - If the repository has no `latest` tag the newest version pinned tag without prefix is returned.
    - Private registries: `harbor.example.com/project/ubuntu:latest` returns e.g. `harbor.example.com/project/ubuntu:26.04`.

```golang
import "github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils"
```

## Subpackages

- [genericregistryutils](genericregistryutils/README.md): Pure in-memory helpers (image name parsing, tag parsing, version comparison, tag selection, digest computation and authentication challenge parsing).
- [nativeregistryutils](nativeregistryutils/README.md): Native Go implementation using the Docker Hub API and the registry HTTP API v2 through the [httputils](../../httputils/README.md) package.
- [testregistry](testregistry/README.md): Fake registry used by the tests.

## Examples

- [Example_GetNewestVersionPinnedImageIdentifier_test.go](Example_GetNewestVersionPinnedImageIdentifier_test.go)

## Specifications

For specifications see [registryutils.spec.md](registryutils.spec.md)
