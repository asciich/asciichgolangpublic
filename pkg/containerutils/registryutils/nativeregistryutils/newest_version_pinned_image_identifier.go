package nativeregistryutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
)

// registryBackend abstracts the way tags and digests are read from a registry.
type registryBackend interface {
	// getNewestPinnedTagByPrefix returns the newest version pinned tag having exactly the given prefix.
	getNewestPinnedTagByPrefix(ctx context.Context, repository string, prefix string) (string, error)

	// getNewestPinnedTagByDigest returns the newest version pinned tag with the same digest as the given tag.
	// A version pinned tag without prefix is replaced by "latest".
	// If the repository has no "latest" tag the newest version pinned tag without prefix is returned.
	getNewestPinnedTagByDigest(ctx context.Context, repository string, tag string) (string, error)
}

// GetNewestVersionPinnedImageIdentifier returns the newest version pinned identifier of the given image, e.g. "ubuntu:26.04".
//
// A tag is version pinned if it consists of an optional prefix followed by a version,
// e.g. "26.04", "base-20260419.0.517065" or "20261203_230241".
// The numbers of the version are separated by dots or underscores and compared numerically.
//
// Which tag is returned depends on the tag of imageName:
//   - Tag with prefix like "base-20260419.0.517065": The prefix is preserved and the newest
//     version pinned tag with the same prefix is returned, e.g. "archlinux:base-20261129.0.632636".
//   - No tag, "latest" or a version only like "24.10" or "20261130_232658": The newest version pinned tag
//     with the same digest as "latest" is returned, e.g. "ubuntu:26.04".
//     If the repository has no "latest" tag the newest version pinned tag without prefix is returned.
//   - Any other tag like "noble": The newest version pinned tag with the same digest as this tag is returned.
//     An error is returned if this tag does not exist.
//
// "latest" is never returned.
// An error is returned if no matching version pinned tag exists.
//
// Docker Hub (no registry host in imageName) and private registries
// implementing the registry HTTP API v2 are supported.
// The identifier of a private registry contains the registry host, e.g. "harbor.example.com/ubuntu:26.04".
// Private registries are accessed anonymously. Registries handing out anonymous bearer tokens
// (e.g. public Harbor projects) are supported.
func GetNewestVersionPinnedImageIdentifier(ctx context.Context, imageName string) (string, error) {
	registry, repository, tag, err := genericregistryutils.ParseImageName(imageName)
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Get newest version pinned image identifier for '%s' started.", imageName)

	var backend registryBackend
	if genericregistryutils.IsDockerHub(registry) {
		backend = &dockerHubBackend{}
	} else {
		backend = &registryV2Backend{registry: registry}
	}

	var pinnedTag string

	prefix, _, isVersionPinned := genericregistryutils.ParseVersionPinnedTag(tag)
	if isVersionPinned && prefix != "" {
		pinnedTag, err = backend.getNewestPinnedTagByPrefix(ctx, repository, prefix)
	} else {
		pinnedTag, err = backend.getNewestPinnedTagByDigest(ctx, repository, tag)
	}
	if err != nil {
		return "", err
	}

	ret := genericregistryutils.GetImageIdentifier(registry, repository, pinnedTag)

	logging.LogInfoByCtxf(ctx, "Get newest version pinned image identifier for '%s' finished. Found '%s'.", imageName, ret)

	return ret, nil
}
