# containerimagehandler specifications

These are the specifications for the [`containerimagehandler` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation:

- The `func PushImage(ctx context.Context, image v1.Image, nameAndTag string, options *containeroptions.PushImageOptions) (string, error)` pushes an image to a repository.
    - A registry can be specified either as part of `nameAndTag` or in `options.Registry`. If both are set, they must match, otherwise an error is returned.
    - `options.Username` / `options.Password` can be set to authenticate with basic auth. If `options.Username` is empty, the default keychain (e.g. local docker credential store) is used instead.
    - Return the full image name and tag of the uploaded container. Including registry if needed. It must be possible to run `docker run --rm -it <returned_string>` afterwards.
- The `func DownloadImage(ctx context.Context, imageNameAndTag string, options *containeroptions.DownloadImageOptions) (v1.Image, name.Reference, error)` downloads an image from a repository.
    - The architecture of the image can be set explicitly using `options.Architecture` (e.g. `amd64` or `arm64`).
    - If `options.Architecture` is not set, or `options` is `nil`, the architecture of the host (`runtime.GOARCH`) is used.
    - If the image does not provide the requested architecture an error is returned.
    - `DownloadImageAsArchive` and `DownloadImageAsTeporaryArchive` download the architecture of the host.
