# registryutils specifications

These are the specifications for the [`registryutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The `GetNewestVersionPinnedImageIdentifier(ctx context.Context, imageName string) (string, error)` returns the newest version pinned image identifier.
    - A tag is version pinned if it consists of an optional prefix followed by a version, e.g. `26.04`, `base-20260419.0.517065` or `20261203_230241`.
        - The version consists of numbers separated by dots or underscores and is compared numerically part by part.
    - Never returns `latest`.
    - Returns an error if no matching version pinned identifier is found.
    - If the tag has a prefix (e.g. `base-`), the prefix is preserved:
        - `archlinux:base-20260419.0.517065` returns `archlinux:base-20261129.0.632636`, or the newest `archlinux:base-<version>` available.
    - If the tag has no prefix (no tag, `latest` or a version only), the newest version pinned tag with the same digest as `latest` is returned:
        - `ubuntu` returns the currently newest released ubuntu image, e.g. `ubuntu:26.04`.
        - `ubuntu:latest` returns the currently newest released ubuntu image, e.g. `ubuntu:26.04`.
        - `ubuntu:24.10` returns `ubuntu:26.04`.
        - `a-helper:20261130_232658` returns the newest timestamp tag, e.g. `a-helper:20261203_230241`.
        - If the repository has no `latest` tag, the newest version pinned tag without prefix is returned.
    - Own registries are supported as well:
        - `harbor.example.com/ubuntu:latest` returns the newest released ubuntu image in the private registry, e.g. `harbor.example.com/ubuntu:26.04`.
        - Registries are accessed anonymously.
            - If the registry asks for a bearer token (`401 Unauthorized` with a `WWW-Authenticate: Bearer` header) an anonymous token is requested and used. This is the case for public Harbor projects.
            - Repositories requiring credentials are not supported. An error is returned.
