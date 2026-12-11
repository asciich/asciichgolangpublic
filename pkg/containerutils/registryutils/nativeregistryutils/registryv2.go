package nativeregistryutils

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"sort"

	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httputilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// Number of tags requested per page. Registries may return fewer.
	registryV2PageSize = 1000

	// Safety limit to never loop endlessly over the pages.
	registryV2MaxPages = 1000

	// Every digest lookup is one request. Limit them to not overload the registry.
	registryV2MaxDigestLookups = 100

	// The manifest types a registry may serve. Needed to get the manifest (and thus the digest)
	// of multi-platform images instead of a single platform manifest.
	manifestAcceptHeader = "application/vnd.oci.image.index.v1+json, " +
		"application/vnd.docker.distribution.manifest.list.v2+json, " +
		"application/vnd.oci.image.manifest.v1+json, " +
		"application/vnd.docker.distribution.manifest.v2+json"

	authenticationHint = "Only anonymous access is supported. Repositories requiring credentials are not supported."
)

// registryV2Backend reads tags and digests from any registry implementing the registry HTTP API v2
// (e.g. Harbor, a self hosted registry:2).
//
// The registry is accessed anonymously. Registries asking for an anonymous bearer token
// (like Harbor does, even for public projects) are supported.
type registryV2Backend struct {
	registry string

	// Bearer token received from the registry. Empty as long as no token was needed.
	token string
}

func (r *registryV2Backend) getNewestPinnedTagByPrefix(ctx context.Context, repository string, prefix string) (string, error) {
	tagNames, err := r.listTagNames(ctx, repository)
	if err != nil {
		return "", err
	}

	ret, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(tagNames, prefix)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to find a version pinned tag with prefix '%s' for '%s/%s': %w", prefix, r.registry, repository, err)
	}

	return ret, nil
}

func (r *registryV2Backend) getNewestPinnedTagByDigest(ctx context.Context, repository string, tag string) (string, error) {
	tagToResolve, err := genericregistryutils.GetTagToResolve(tag)
	if err != nil {
		return "", err
	}

	wantedDigest, exists, err := r.getManifestDigestIfExists(ctx, repository, tagToResolve)
	if err != nil {
		return "", err
	}

	if !exists && tagToResolve != latestTag {
		return "", tracederrors.TracedErrorf("The tag '%s' does not exist in '%s/%s'.", tagToResolve, r.registry, repository)
	}

	tagNames, err := r.listTagNames(ctx, repository)
	if err != nil {
		return "", err
	}

	if !exists {
		// Repositories without "latest" tag: Use the newest version pinned tag without prefix.
		logging.LogInfoByCtxf(ctx, "The tag '%s' does not exist in '%s/%s'. The newest version pinned tag without prefix is used instead.", latestTag, r.registry, repository)

		ret, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(tagNames, "")
		if err != nil {
			return "", tracederrors.TracedErrorf("The tag '%s' does not exist in '%s/%s' and there is no version pinned tag without prefix. Specify a tag with prefix to search for: %w", latestTag, r.registry, repository, err)
		}

		return ret, nil
	}

	// Tags without prefix first, newest first. So the first match is the wanted tag.
	candidates := genericregistryutils.SortVersionPinnedTagsPreferredFirst(tagNames)

	for i, candidate := range candidates {
		if i >= registryV2MaxDigestLookups {
			return "", tracederrors.TracedErrorf(
				"No version pinned tag with the digest of '%s/%s:%s' found within the newest '%d' version pinned tags.",
				r.registry, repository, tagToResolve, registryV2MaxDigestLookups,
			)
		}

		digest, err := r.getManifestDigest(ctx, repository, candidate)
		if err != nil {
			return "", err
		}

		if digest == wantedDigest {
			return candidate, nil
		}
	}

	return "", tracederrors.TracedErrorf(
		"No version pinned tag with the digest of '%s/%s:%s' found.",
		r.registry, repository, tagToResolve,
	)
}

// sendRequestWithToken sends a GET request. The bearer token is added if one was received before.
func (r *registryV2Backend) sendRequestWithToken(ctx context.Context, requestUrl string, headers map[string]string) (httputilsinterfaces.Response, error) {
	requestHeaders := make(map[string]string, len(headers)+1)
	maps.Copy(requestHeaders, headers)

	if r.token != "" {
		requestHeaders["Authorization"] = "Bearer " + r.token
	}

	return httputils.SendRequest(
		ctx,
		&httpoptions.RequestOptions{
			Url:    requestUrl,
			Header: requestHeaders,
		},
	)
}

// sendRequest sends a GET request and handles the anonymous bearer token flow:
//
//  1. The request is sent, with the token if there is one.
//  2. On "401 Unauthorized" the "WWW-Authenticate" header is evaluated, an anonymous token is requested
//     and the request is repeated once.
//
// For unexpected status codes the response is returned together with the error.
// This allows the caller to evaluate the status code (e.g. 404 not found).
func (r *registryV2Backend) sendRequest(ctx context.Context, requestUrl string, headers map[string]string) (httputilsinterfaces.Response, error) {
	response, err := r.sendRequestWithToken(ctx, requestUrl, headers)
	if err == nil {
		return response, nil
	}

	if response == nil || !httpgeneric.IsErrorUnexpectedStatusCode(err) || !response.IsStatusCode(http.StatusUnauthorized) {
		return response, err
	}

	challenge, headerErr := response.GetHeader("WWW-Authenticate")
	if headerErr != nil {
		return nil, tracederrors.TracedErrorf("The registry answered with 401 Unauthorized but sent no 'WWW-Authenticate' header: %w", err)
	}

	if r.token != "" {
		logging.LogInfoByCtxf(ctx, "The token of registry '%s' was rejected. Going to request a new token.", r.registry)
	}

	err = r.requestAnonymousToken(ctx, challenge)
	if err != nil {
		return nil, err
	}

	return r.sendRequestWithToken(ctx, requestUrl, headers)
}

// requestAnonymousToken requests a token without credentials as described in the "WWW-Authenticate" header.
func (r *registryV2Backend) requestAnonymousToken(ctx context.Context, wwwAuthenticate string) error {
	challenge, err := genericregistryutils.ParseAuthChallenge(wwwAuthenticate)
	if err != nil {
		return err
	}

	if challenge.Scheme != "bearer" {
		return tracederrors.TracedErrorf("Registry '%s' requires '%s' authentication. %s", r.registry, challenge.Scheme, authenticationHint)
	}

	tokenUrl, err := genericregistryutils.GetBearerTokenUrl(ctx, challenge)
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Registry '%s' asks for a bearer token. Request an anonymous token started.", r.registry)

	parsed := struct {
		Token       string `json:"token"`
		AccessToken string `json:"access_token"`
	}{}
	err = httputils.SendRequestAndUnmarshalJsonBody(ctx, &httpoptions.RequestOptions{Url: tokenUrl}, &parsed)
	if err != nil {
		if httpgeneric.IsErrorUnexpectedStatusCode(err) {
			return tracederrors.TracedErrorf("The registry '%s' did not hand out an anonymous token. The repository probably requires credentials. %s %w", r.registry, authenticationHint, err)
		}

		return tracederrors.TracedErrorf("Request an anonymous token from registry '%s' failed: %w", r.registry, err)
	}

	token := parsed.Token
	if token == "" {
		token = parsed.AccessToken
	}

	if token == "" {
		return tracederrors.TracedErrorf("The token response of registry '%s' contains no token.", r.registry)
	}

	r.token = token

	logging.LogInfoByCtxf(ctx, "Request an anonymous token from registry '%s' finished.", r.registry)

	return nil
}

// listTagNames returns all tag names of the repository sorted alphabetically.
//
// Pages are requested using "n" and "last".
// Registries ignoring "n" and "last" return all tags in the first request. No new tags
// in a following request ends the loop.
func (r *registryV2Backend) listTagNames(ctx context.Context, repository string) ([]string, error) {
	baseUrl, err := genericregistryutils.GetRegistryBaseUrl(r.registry)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "List tag names of '%s/%s' started.", r.registry, repository)

	seen := map[string]struct{}{}
	last := ""

	for range registryV2MaxPages {
		requestUrl := fmt.Sprintf("%s/v2/%s/tags/list?n=%d", baseUrl, repository, registryV2PageSize)
		if last != "" {
			requestUrl += "&last=" + url.QueryEscape(last)
		}

		response, err := r.sendRequest(ctx, requestUrl, nil)
		if err != nil {
			return nil, tracederrors.TracedErrorf("List tags of '%s/%s' failed. %s %w", r.registry, repository, authenticationHint, err)
		}

		parsed := struct {
			Tags []string `json:"tags"`
		}{}
		err = response.UnmarshalBodyAsJson(&parsed)
		if err != nil {
			return nil, tracederrors.TracedErrorf("List tags of '%s/%s' failed: %w", r.registry, repository, err)
		}

		added := 0
		for _, tag := range parsed.Tags {
			if _, exists := seen[tag]; !exists {
				seen[tag] = struct{}{}
				added++
			}
		}

		if added == 0 {
			ret := make([]string, 0, len(seen))
			for tag := range seen {
				ret = append(ret, tag)
			}
			sort.Strings(ret)

			logging.LogInfoByCtxf(ctx, "List tag names of '%s/%s' finished. Found '%d' tags.", r.registry, repository, len(ret))

			return ret, nil
		}

		last = parsed.Tags[len(parsed.Tags)-1]
	}

	return nil, tracederrors.TracedErrorf("Listing tags of '%s/%s' did not finish after '%d' pages.", r.registry, repository, registryV2MaxPages)
}

// getManifestDigest returns the digest of the manifest behind the tag.
// An error is returned if the tag does not exist.
func (r *registryV2Backend) getManifestDigest(ctx context.Context, repository string, tag string) (string, error) {
	digest, exists, err := r.getManifestDigestIfExists(ctx, repository, tag)
	if err != nil {
		return "", err
	}

	if !exists {
		return "", tracederrors.TracedErrorf("The tag '%s' does not exist in '%s/%s'.", tag, r.registry, repository)
	}

	return digest, nil
}

// getManifestDigestIfExists returns the digest of the manifest behind the tag.
// exists is false if the tag does not exist (HTTP status 404).
//
// The "Docker-Content-Digest" header of the registry is used.
// If the registry does not send it the digest is computed as sha256 of the manifest bytes.
func (r *registryV2Backend) getManifestDigestIfExists(ctx context.Context, repository string, tag string) (digest string, exists bool, err error) {
	baseUrl, err := genericregistryutils.GetRegistryBaseUrl(r.registry)
	if err != nil {
		return "", false, err
	}

	requestUrl := fmt.Sprintf("%s/v2/%s/manifests/%s", baseUrl, repository, url.PathEscape(tag))

	response, err := r.sendRequest(ctx, requestUrl, map[string]string{"Accept": manifestAcceptHeader})
	if err != nil {
		if response != nil && response.IsStatusCode(http.StatusNotFound) {
			return "", false, nil
		}

		return "", false, tracederrors.TracedErrorf("Get manifest of '%s/%s:%s' failed. %s %w", r.registry, repository, tag, authenticationHint, err)
	}

	digest, err = response.GetHeader("Docker-Content-Digest")
	if err != nil && !httpgeneric.IsErrorHeaderNotFound(err) {
		return "", false, err
	}

	if err == nil && digest != "" {
		return digest, true, nil
	}

	logging.LogInfoByCtxf(ctx, "Registry '%s' sent no 'Docker-Content-Digest' header for '%s:%s'. Compute the digest from the manifest.", r.registry, repository, tag)

	manifest, err := response.GetBodyAsBytes()
	if err != nil {
		return "", false, err
	}

	digest, err = genericregistryutils.ComputeManifestDigest(manifest)
	if err != nil {
		return "", false, tracederrors.TracedErrorf("Compute digest of '%s/%s:%s' failed: %w", r.registry, repository, tag, err)
	}

	return digest, true, nil
}
