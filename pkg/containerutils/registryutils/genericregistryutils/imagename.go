package genericregistryutils

import (
	"net"
	"slices"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// DockerHubRegistry is the registry name used for images hosted on Docker Hub.
const DockerHubRegistry = "docker.io"

var dockerHubAliases = []string{"docker.io", "index.docker.io", "registry-1.docker.io"}

// IsDockerHub returns true if the registry is Docker Hub.
func IsDockerHub(registry string) bool {
	return registry == DockerHubRegistry
}

func looksLikeRegistryHost(part string) bool {
	return strings.ContainsAny(part, ".:") || part == "localhost"
}

// ParseImageName splits an image name into registry, repository and tag.
//
// The tag defaults to "latest". Images without registry are hosted on Docker Hub:
// the registry is then DockerHubRegistry and official images get the "library/" prefix.
//
// Examples:
//   - "ubuntu" returns "docker.io", "library/ubuntu", "latest".
//   - "user/image:1.2" returns "docker.io", "user/image", "1.2".
//   - "harbor.example.com/ubuntu:latest" returns "harbor.example.com", "ubuntu", "latest".
//   - "localhost:5000/team/app:1.0" returns "localhost:5000", "team/app", "1.0".
//
// Image names containing a digest ("@sha256:...") are not supported.
func ParseImageName(imageName string) (registry string, repository string, tag string, err error) {
	if imageName == "" {
		return "", "", "", tracederrors.TracedErrorEmptyString("imageName")
	}

	if strings.Contains(imageName, "@") {
		return "", "", "", tracederrors.TracedErrorf("Image name '%s' contains a digest. Only names with optional tag are supported.", imageName)
	}

	name := imageName

	tag = "latest"
	lastSlash := strings.LastIndex(name, "/")
	lastColon := strings.LastIndex(name, ":")
	if lastColon > lastSlash {
		tag = name[lastColon+1:]
		name = name[:lastColon]
	}

	if name == "" || tag == "" {
		return "", "", "", tracederrors.TracedErrorf("Invalid image name '%s'.", imageName)
	}

	registry = DockerHubRegistry
	if strings.Contains(name, "/") {
		first, rest, _ := strings.Cut(name, "/")
		if looksLikeRegistryHost(first) {
			registry = first
			name = rest
		}
	}

	if slices.Contains(dockerHubAliases, registry) {
		registry = DockerHubRegistry
	}

	if name == "" {
		return "", "", "", tracederrors.TracedErrorf("Invalid image name '%s'. The repository is empty.", imageName)
	}

	if IsDockerHub(registry) && !strings.Contains(name, "/") {
		name = "library/" + name
	}

	return registry, name, tag, nil
}

// GetRegistryBaseUrl returns the base URL (scheme and host) of a registry.
//
// "https" is used for all registries except the loopback hosts
// "localhost", "127.0.0.1" and "::1" which use "http".
func GetRegistryBaseUrl(registry string) (string, error) {
	if registry == "" {
		return "", tracederrors.TracedErrorEmptyString("registry")
	}

	host := registry
	splittedHost, _, err := net.SplitHostPort(registry)
	if err == nil {
		host = splittedHost
	}

	scheme := "https"
	switch host {
	case "localhost", "127.0.0.1", "::1", "[::1]":
		scheme = "http"
	}

	return scheme + "://" + registry, nil
}

// GetImageIdentifier returns the identifier of an image.
//
//   - Docker Hub: "<name>:<tag>". The "library/" prefix of official images is omitted.
//   - Other registries: "<registry>/<repository>:<tag>".
func GetImageIdentifier(registry string, repository string, tag string) string {
	if IsDockerHub(registry) {
		return strings.TrimPrefix(repository, "library/") + ":" + tag
	}

	return registry + "/" + repository + ":" + tag
}
