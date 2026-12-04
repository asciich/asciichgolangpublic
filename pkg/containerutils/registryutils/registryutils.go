package registryutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/nativeregistryutils"
)

// GetNewestVersionPinnedImageIdentifier returns the newest version pinned identifier of the given image.
//
// A tag is version pinned if it consists of an optional prefix followed by a version,
// e.g. "26.04", "base-20260419.0.517065" or "20261203_230241".
// The numbers of the version are separated by dots or underscores.
//
// Examples:
//   - "ubuntu" returns e.g. "ubuntu:26.04"
//   - "ubuntu:latest" returns e.g. "ubuntu:26.04"
//   - "ubuntu:24.10" returns e.g. "ubuntu:26.04"
//   - "archlinux:base-20260419.0.517065" returns e.g. "archlinux:base-20261129.0.632636" (the prefix is preserved)
//   - "harbor.example.com/project/ubuntu:latest" returns e.g. "harbor.example.com/project/ubuntu:26.04" (private registry)
//   - "harbor.example.com/project/a-helper:20261130_232658" returns e.g. "harbor.example.com/project/a-helper:20261203_230241"
//
// If the repository has no "latest" tag the newest version pinned tag without prefix is returned.
// "latest" is never returned. An error is returned if no matching version pinned identifier is found.
//
// Docker Hub and private registries implementing the registry HTTP API v2 are supported.
// Private registries are accessed anonymously. This includes registries handing out anonymous
// bearer tokens (e.g. public Harbor projects). Repositories requiring credentials are not supported.
func GetNewestVersionPinnedImageIdentifier(ctx context.Context, imageName string) (string, error) {
	return nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, imageName)
}
