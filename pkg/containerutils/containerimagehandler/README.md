# containerimagehandler

Handle container images without a runnig daemon like Docker.
This makes the handling fast and available in buildsystems where no Docker or other container runtime is available.

## Architecture selection when downloading

`DownloadImage` takes `containeroptions.DownloadImageOptions`. The architecture of the image to download can be set explicitly using `Architecture` (e.g. `amd64` or `arm64`).
If it is not set, the architecture of the host is used.

# Examples:

* [Add and delete files in a container image archive file](./example_addanddeletefilesinarchive_test.go)
* [Download a container image as archive file](./example_downloadimageasarchive_test.go)

## Specifications

For specifications see [containerimagehandler.spec.md](containerimagehandler.spec.md)
