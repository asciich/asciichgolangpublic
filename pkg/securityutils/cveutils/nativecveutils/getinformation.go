package nativecveutils

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/cveutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/genericcveutils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

// The KEV catalog is a few MB. Anything above this limit is certainly wrong.
const maxResponseBytes = 64 << 20

// GetInformation returns the details URL, description, score, affected versions and CISA KEV status of a CVE.
//
// Sources:
//   - CVE.org record: primary source. An error wrapping genericcveutils.ErrCveNotFound is returned if it does not exist.
//   - NVD: fallback if the CVE.org record has no score or no affected versions. A failing NVD lookup is not fatal and added as note.
//   - CISA KEV: exploitation status. A failing KEV lookup is not fatal and added as note.
func GetInformation(ctx context.Context, cveId string, options *cveutilsoptions.GetInformationOptions) (*genericcveutils.Information, error) {
	normalizedId, err := genericcveutils.NormalizeCveId(cveId)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Get information of '%s' started.", normalizedId)

	ret, err := fetchCveOrgInformation(ctx, normalizedId, options)
	if err != nil {
		return nil, err
	}

	if ret.State != genericcveutils.StateRejected {
		needsNvd := ret.Score == nil || !ret.HasReadableVersions()
		if needsNvd && !options.IsNvdSkipped() {
			nvd, err := fetchNvdInformation(ctx, normalizedId, options)
			if err != nil {
				logging.LogInfoByCtxf(ctx, "Ignoring the failed NVD fallback lookup for '%s' since the CVE.org record is still usable: %s", normalizedId, err)
				ret.Notes = append(ret.Notes, fmt.Sprintf("NVD fallback lookup failed: %s", err))
			} else {
				ret.ApplyNvdFallback(nvd)
			}
		}

		if !options.IsKevSkipped() {
			kev, err := fetchKevStatus(ctx, normalizedId, options)
			if err != nil {
				logging.LogInfoByCtxf(ctx, "Ignoring the failed CISA KEV lookup for '%s' since the CVE.org record is still usable: %s", normalizedId, err)
				ret.Notes = append(ret.Notes, fmt.Sprintf("CISA KEV lookup failed: %s", err))
			} else {
				ret.Kev = kev
			}
		}
	}

	logging.LogInfoByCtxf(ctx, "Get information of '%s' finished. State='%s', score available='%v', '%d' affected products.", normalizedId, ret.State, ret.Score != nil, len(ret.Affected))

	return ret, nil
}

func fetchCveOrgInformation(ctx context.Context, cveId string, options *cveutilsoptions.GetInformationOptions) (*genericcveutils.Information, error) {
	logging.LogInfoByCtxf(ctx, "Fetch CVE.org record of '%s'.", cveId)

	result, err := httpGet(ctx, joinPath(options.GetCveOrgApiUrl(), cveId), nil, options.GetTimeout())
	if err != nil {
		return nil, err
	}

	switch result.StatusCode {
	case http.StatusOK:
		return genericcveutils.ParseCveRecord(result.Body, cveId)
	case http.StatusNotFound:
		return nil, tracederrors.TracedErrorf("'%s' not found at CVE.org. It does not exist or is reserved and not public yet: %w", cveId, genericcveutils.ErrCveNotFound)
	default:
		return nil, tracederrors.TracedErrorf("Fetching the CVE.org record of '%s' failed with HTTP status '%d'.", cveId, result.StatusCode)
	}
}

func fetchNvdInformation(ctx context.Context, cveId string, options *cveutilsoptions.GetInformationOptions) (*genericcveutils.NvdInformation, error) {
	logging.LogInfoByCtxf(ctx, "Fetch NVD record of '%s' as fallback.", cveId)

	headers := map[string]string{}
	if options.GetNvdApiKey() != "" {
		headers["apiKey"] = options.GetNvdApiKey()
	}

	result, err := httpGet(ctx, strings.TrimSuffix(options.GetNvdApiUrl(), "/")+"?cveId="+cveId, headers, options.GetTimeout())
	if err != nil {
		return nil, err
	}

	switch result.StatusCode {
	case http.StatusOK:
		return genericcveutils.ParseNvdResponse(result.Body, cveId)
	case http.StatusForbidden, http.StatusTooManyRequests:
		return nil, tracederrors.TracedErrorf("The NVD rejected the request for '%s' with HTTP status '%d'. This is usually the rate limit. An NVD API key gives higher limits.", cveId, result.StatusCode)
	default:
		return nil, tracederrors.TracedErrorf("Fetching the NVD record of '%s' failed with HTTP status '%d'.", cveId, result.StatusCode)
	}
}

func fetchKevStatus(ctx context.Context, cveId string, options *cveutilsoptions.GetInformationOptions) (*genericcveutils.KevStatus, error) {
	logging.LogInfoByCtxf(ctx, "Check '%s' against the CISA KEV catalog.", cveId)

	result, err := httpGet(ctx, options.GetKevUrl(), nil, options.GetTimeout())
	if err != nil {
		return nil, err
	}

	if result.StatusCode != http.StatusOK {
		return nil, tracederrors.TracedErrorf("Fetching the CISA KEV catalog failed with HTTP status '%d'.", result.StatusCode)
	}

	return genericcveutils.ParseKevCatalog(result.Body, cveId)
}

// Appends a path element to a base URL.
func joinPath(baseUrl string, element string) string {
	return strings.TrimSuffix(baseUrl, "/") + "/" + element
}

type httpResult struct {
	StatusCode int
	Body       []byte
}

// Performs a GET request. Any HTTP status is returned to the caller, only transport problems are errors.
func httpGet(ctx context.Context, rawUrl string, headers map[string]string, timeout time.Duration) (*httpResult, error) {
	requestUrl, err := urlsutils.ParseUrlAsString(ctx, rawUrl, &urlsoptions.ParseOptions{DefaultScheme: "https"})
	if err != nil {
		return nil, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, requestUrl, nil)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create the HTTP request: %w", err)
	}

	request.Header.Set("Accept", "application/json")
	request.Header.Set("User-Agent", "asciichgolangpublic-cveutils")
	for key, value := range headers {
		request.Header.Set(key, value)
	}

	client := &http.Client{Timeout: timeout}

	response, err := client.Do(request)
	if err != nil {
		return nil, tracederrors.TracedErrorf("HTTP request failed: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponseBytes))
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to read the HTTP response body: %w", err)
	}

	return &httpResult{StatusCode: response.StatusCode, Body: body}, nil
}
