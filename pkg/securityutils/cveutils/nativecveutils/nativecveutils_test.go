package nativecveutils_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/cveutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/genericcveutils"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/nativecveutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

const cveWithScoreAndVersions = `{
  "cveMetadata": {"cveId": "CVE-2099-0001", "state": "PUBLISHED"},
  "containers": {"cna": {
    "providerMetadata": {"shortName": "vendor"},
    "descriptions": [{"lang": "en", "value": "A complete record."}],
    "affected": [{"vendor": "Vendor", "product": "Product", "versions": [{"version": "1.0", "lessThan": "1.2", "status": "affected"}]}],
    "metrics": [{"cvssV3_1": {"version": "3.1", "vectorString": "CVSS:3.1/AV:N", "baseScore": 8.1, "baseSeverity": "HIGH"}}]
  }}
}`

const cveWithoutScore = `{
  "cveMetadata": {"cveId": "CVE-2099-0002", "state": "PUBLISHED"},
  "containers": {"cna": {
    "providerMetadata": {"shortName": "vendor"},
    "descriptions": [{"lang": "en", "value": "A fresh record without score."}]
  }}
}`

const nvdForCveWithoutScore = `{
  "vulnerabilities": [{"cve": {
    "id": "CVE-2099-0002",
    "metrics": {"cvssMetricV31": [{"source": "nvd@nist.gov", "type": "Primary",
      "cvssData": {"version": "3.1", "vectorString": "CVSS:3.1/AV:N", "baseScore": 9.8, "baseSeverity": "CRITICAL"}}]},
    "configurations": [{"nodes": [{"operator": "OR", "cpeMatch": [
      {"vulnerable": true, "criteria": "cpe:2.3:a:vendor:product:*:*:*:*:*:*:*:*", "versionEndExcluding": "3.4"}
    ]}]}]
  }}]
}`

const kevCatalog = `{"vulnerabilities": [{"cveID": "CVE-2099-0001", "dateAdded": "2099-01-01", "dueDate": "2099-01-22", "knownRansomwareCampaignUse": "Unknown"}]}`

type testResponse struct {
	Status int
	Body   string
}

// Starts a test server. Unknown paths return 404. Returns the base URL and a function returning the number of requests per path.
func startServer(t *testing.T, ctx context.Context, responses map[string]testResponse) (string, func(path string) int) {
	var mutex sync.Mutex
	hits := map[string]int{}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		hits[r.URL.Path]++
		mutex.Unlock()

		response, ok := responses[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}

		w.WriteHeader(response.Status)
		_, _ = w.Write([]byte(response.Body))
	}))
	t.Cleanup(server.Close)

	baseUrl, err := urlsutils.ParseUrlAsString(ctx, server.URL, nil)
	require.NoError(t, err)

	return baseUrl, func(path string) int {
		mutex.Lock()
		defer mutex.Unlock()
		return hits[path]
	}
}

func testOptions(baseUrl string) *cveutilsoptions.GetInformationOptions {
	return &cveutilsoptions.GetInformationOptions{
		CveOrgApiUrl: baseUrl + "/cve",
		NvdApiUrl:    baseUrl + "/nvd",
		KevUrl:       baseUrl + "/kev",
	}
}

func TestNativeCveUtils_GetInformation(t *testing.T) {
	ctx := context.Background()

	t.Run("complete CVE.org record does not query the NVD", func(t *testing.T) {
		baseUrl, hits := startServer(t, ctx, map[string]testResponse{
			"/cve/CVE-2099-0001": {http.StatusOK, cveWithScoreAndVersions},
			"/kev":               {http.StatusOK, kevCatalog},
		})

		info, err := nativecveutils.GetInformation(ctx, "cve-2099-0001", testOptions(baseUrl))
		require.NoError(t, err)

		require.EqualValues(t, "CVE-2099-0001", info.Id)
		require.InDelta(t, 8.1, info.Score.Score, 0.001)
		require.EqualValues(t, "vendor", info.Score.Source)
		require.Len(t, info.Affected, 1)
		require.EqualValues(t, []string{">= 1.0, < 1.2"}, info.Affected[0].Versions)
		require.NotNil(t, info.Kev)
		require.True(t, info.Kev.Listed)
		require.Equal(t, 0, hits("/nvd"))
		require.Empty(t, info.Notes)
	})

	t.Run("missing score and versions are taken from the NVD", func(t *testing.T) {
		baseUrl, hits := startServer(t, ctx, map[string]testResponse{
			"/cve/CVE-2099-0002": {http.StatusOK, cveWithoutScore},
			"/nvd":               {http.StatusOK, nvdForCveWithoutScore},
			"/kev":               {http.StatusOK, kevCatalog},
		})

		info, err := nativecveutils.GetInformation(ctx, "CVE-2099-0002", testOptions(baseUrl))
		require.NoError(t, err)

		require.Equal(t, 1, hits("/nvd"))
		require.InDelta(t, 9.8, info.Score.Score, 0.001)
		require.EqualValues(t, "NVD (nvd@nist.gov)", info.Score.Source)
		require.Len(t, info.Affected, 1)
		require.EqualValues(t, []string{"< 3.4"}, info.Affected[0].Versions)
		require.EqualValues(t, "NVD (CPE configurations)", info.AffectedSource)
		require.False(t, info.Kev.Listed)
	})

	t.Run("failing NVD lookup is not fatal", func(t *testing.T) {
		baseUrl, _ := startServer(t, ctx, map[string]testResponse{
			"/cve/CVE-2099-0002": {http.StatusOK, cveWithoutScore},
			"/nvd":               {http.StatusTooManyRequests, ""},
			"/kev":               {http.StatusOK, kevCatalog},
		})

		info, err := nativecveutils.GetInformation(ctx, "CVE-2099-0002", testOptions(baseUrl))
		require.NoError(t, err)
		require.Nil(t, info.Score)
		require.Len(t, info.Notes, 1)
	})

	t.Run("failing KEV lookup is not fatal", func(t *testing.T) {
		baseUrl, _ := startServer(t, ctx, map[string]testResponse{
			"/cve/CVE-2099-0001": {http.StatusOK, cveWithScoreAndVersions},
			"/kev":               {http.StatusInternalServerError, ""},
		})

		info, err := nativecveutils.GetInformation(ctx, "CVE-2099-0001", testOptions(baseUrl))
		require.NoError(t, err)
		require.Nil(t, info.Kev)
		require.Len(t, info.Notes, 1)
	})

	t.Run("NVD and KEV can be skipped", func(t *testing.T) {
		baseUrl, hits := startServer(t, ctx, map[string]testResponse{
			"/cve/CVE-2099-0002": {http.StatusOK, cveWithoutScore},
			"/nvd":               {http.StatusOK, nvdForCveWithoutScore},
			"/kev":               {http.StatusOK, kevCatalog},
		})

		options := testOptions(baseUrl)
		options.SkipNvd = true
		options.SkipKev = true

		info, err := nativecveutils.GetInformation(ctx, "CVE-2099-0002", options)
		require.NoError(t, err)
		require.Nil(t, info.Score)
		require.Nil(t, info.Kev)
		require.Equal(t, 0, hits("/nvd"))
		require.Equal(t, 0, hits("/kev"))
	})

	t.Run("unknown CVE", func(t *testing.T) {
		baseUrl, _ := startServer(t, ctx, map[string]testResponse{})

		_, err := nativecveutils.GetInformation(ctx, "CVE-2099-9999", testOptions(baseUrl))
		require.ErrorIs(t, err, genericcveutils.ErrCveNotFound)
	})

	t.Run("invalid id", func(t *testing.T) {
		_, err := nativecveutils.GetInformation(ctx, "not-a-cve", nil)
		require.ErrorIs(t, err, genericcveutils.ErrInvalidCveId)
	})
}
