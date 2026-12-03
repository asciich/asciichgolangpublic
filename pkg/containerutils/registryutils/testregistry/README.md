# testregistry

The `testregistry` package provides a minimal fake container registry (Registry HTTP API v2) for tests.
It serves the tags and manifests of one repository on a loopback address and needs no network access.

It is used to test the [registryutils](../README.md) package.
