package nativeregistryutils

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// The tag used if no tag is specified.
	latestTag = "latest"

	dockerHubApiBaseUrl = "https://hub.docker.com/v2/repositories/"

	// Maximum number of tags per page supported by the Docker Hub API.
	dockerHubPageSize = 100

	// Safety limit to never loop endlessly over the pages.
	dockerHubMaxPages = 100
)

type dockerHubTag struct {
	Name   string `json:"name"`
	Digest string `json:"digest"`
}

type dockerHubTagList struct {
	Next    string         `json:"next"`
	Results []dockerHubTag `json:"results"`
}

// dockerHubBackend reads tags and digests using the Docker Hub API.
// This API returns the digest together with the tag, so no manifest has to be requested.
type dockerHubBackend struct{}

func (d *dockerHubBackend) getNewestPinnedTagByPrefix(ctx context.Context, repository string, prefix string) (string, error) {
	tagDigests, err := listDockerHubTagDigests(ctx, repository, prefix)
	if err != nil {
		return "", err
	}

	ret, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(slices.Collect(maps.Keys(tagDigests)), prefix)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to find a version pinned tag with prefix '%s' for '%s': %w", prefix, repository, err)
	}

	return ret, nil
}

func (d *dockerHubBackend) getNewestPinnedTagByDigest(ctx context.Context, repository string, tag string) (string, error) {
	tagToResolve, err := genericregistryutils.GetTagToResolve(tag)
	if err != nil {
		return "", err
	}

	wantedDigest, exists, err := getDockerHubTagDigestIfExists(ctx, repository, tagToResolve)
	if err != nil {
		return "", err
	}

	if !exists && tagToResolve != latestTag {
		return "", tracederrors.TracedErrorf("The tag '%s' does not exist in '%s'.", tagToResolve, repository)
	}

	tagDigests, err := listDockerHubTagDigests(ctx, repository, "")
	if err != nil {
		return "", err
	}

	if !exists {
		// Repositories without "latest" tag: Use the newest version pinned tag without prefix.
		logging.LogInfoByCtxf(ctx, "The tag '%s' does not exist in '%s'. The newest version pinned tag without prefix is used instead.", latestTag, repository)

		ret, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(slices.Collect(maps.Keys(tagDigests)), "")
		if err != nil {
			return "", tracederrors.TracedErrorf("The tag '%s' does not exist in '%s' and there is no version pinned tag without prefix. Specify a tag with prefix to search for: %w", latestTag, repository, err)
		}

		return ret, nil
	}

	ret, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(tagDigests, wantedDigest)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to find a version pinned tag for '%s:%s': %w", repository, tagToResolve, err)
	}

	return ret, nil
}

// getDockerHubTagDigestIfExists returns the digest of a single tag of the repository.
// exists is false if the tag does not exist (HTTP status 404).
func getDockerHubTagDigestIfExists(ctx context.Context, repository string, tag string) (digest string, exists bool, err error) {
	requestUrl := dockerHubApiBaseUrl + repository + "/tags/" + url.PathEscape(tag) + "/"

	response, err := httputils.SendRequest(ctx, &httpoptions.RequestOptions{Url: requestUrl})
	if err != nil {
		if response != nil && response.IsStatusCode(http.StatusNotFound) {
			return "", false, nil
		}

		return "", false, tracederrors.TracedErrorf("Get digest of '%s:%s' failed: %w", repository, tag, err)
	}

	parsed := dockerHubTag{}
	err = response.UnmarshalBodyAsJson(&parsed)
	if err != nil {
		return "", false, tracederrors.TracedErrorf("Get digest of '%s:%s' failed: %w", repository, tag, err)
	}

	if parsed.Digest == "" {
		return "", false, tracederrors.TracedErrorf("No digest returned for '%s:%s'.", repository, tag)
	}

	return parsed.Digest, true, nil
}

// listDockerHubTagDigests returns the tags of the repository as map tag name -> digest.
//
// If nameFilter is not empty only tags containing nameFilter are requested.
// This reduces the number of requests for images with many tags like archlinux.
func listDockerHubTagDigests(ctx context.Context, repository string, nameFilter string) (map[string]string, error) {
	ret := map[string]string{}

	nextUrl := fmt.Sprintf("%s%s/tags?page_size=%d", dockerHubApiBaseUrl, repository, dockerHubPageSize)
	if nameFilter != "" {
		nextUrl += "&name=" + url.QueryEscape(nameFilter)
	}

	for range dockerHubMaxPages {
		parsed := dockerHubTagList{}
		err := httputils.SendRequestAndUnmarshalJsonBody(ctx, &httpoptions.RequestOptions{Url: nextUrl}, &parsed)
		if err != nil {
			return nil, tracederrors.TracedErrorf("List tags of '%s' failed: %w", repository, err)
		}

		for _, tag := range parsed.Results {
			if tag.Name == "" || tag.Digest == "" {
				continue
			}

			ret[tag.Name] = tag.Digest
		}

		if parsed.Next == "" {
			logging.LogInfoByCtxf(ctx, "Listed '%d' tags of '%s'.", len(ret), repository)
			return ret, nil
		}

		if !strings.HasPrefix(parsed.Next, dockerHubApiBaseUrl) {
			return nil, tracederrors.TracedErrorf("Unexpected next page URL '%s' while listing tags of '%s'.", parsed.Next, repository)
		}

		nextUrl = parsed.Next
	}

	return nil, tracederrors.TracedErrorf("Listing tags of '%s' did not finish after '%d' pages.", repository, dockerHubMaxPages)
}
