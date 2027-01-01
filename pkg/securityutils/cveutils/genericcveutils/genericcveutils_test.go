package genericcveutils_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/genericcveutils"
)

const testCveRecord = `{
  "cveMetadata": {"cveId": "CVE-2021-44228", "state": "PUBLISHED"},
  "containers": {
    "cna": {
      "providerMetadata": {"shortName": "apache"},
      "descriptions": [{"lang": "en", "value": "Log4j2 JNDI issue."}],
      "affected": [{
        "vendor": "Apache", "product": "Log4j2", "defaultStatus": "unaffected",
        "versions": [
          {"version": "2.0-beta9", "lessThan": "2.3.1", "status": "affected"},
          {"version": "2.4", "lessThan": "2.12.2", "status": "affected"}
        ]
      }],
      "metrics": [{"cvssV3_0": {"version": "3.0", "vectorString": "CVSS:3.0/AV:N", "baseScore": 9.0, "baseSeverity": "CRITICAL"}}]
    },
    "adp": [{
      "providerMetadata": {"shortName": "CISA-ADP"},
      "metrics": [{"cvssV3_1": {"version": "3.1", "vectorString": "CVSS:3.1/AV:N/AC:L", "baseScore": 10.0, "baseSeverity": "CRITICAL"}}]
    }]
  }
}`

const testRejectedRecord = `{
  "cveMetadata": {"cveId": "CVE-2099-0003", "state": "REJECTED"},
  "containers": {"cna": {"rejectedReasons": [{"lang": "en", "value": "Duplicate of another CVE."}]}}
}`

const testNvdResponse = `{
  "vulnerabilities": [{
    "cve": {
      "id": "CVE-2099-0002",
      "metrics": {
        "cvssMetricV2": [{"source": "nvd@nist.gov", "type": "Primary", "baseSeverity": "HIGH",
          "cvssData": {"version": "2.0", "vectorString": "AV:N/AC:L/Au:N/C:P/I:P/A:P", "baseScore": 7.5}}],
        "cvssMetricV31": [{"source": "nvd@nist.gov", "type": "Primary",
          "cvssData": {"version": "3.1", "vectorString": "CVSS:3.1/AV:N/AC:L", "baseScore": 9.8, "baseSeverity": "CRITICAL"}}]
      },
      "configurations": [{"nodes": [{"operator": "OR", "negate": false, "cpeMatch": [
        {"vulnerable": true, "criteria": "cpe:2.3:a:vendor:product:*:*:*:*:*:*:*:*", "versionStartIncluding": "1.0", "versionEndExcluding": "1.5"},
        {"vulnerable": true, "criteria": "cpe:2.3:a:vendor:product:2.0:beta1:*:*:*:*:*:*"},
        {"vulnerable": false, "criteria": "cpe:2.3:o:linux:linux_kernel:-:*:*:*:*:*:*:*"}
      ]}]}]
    }
  }]
}`

const testKevCatalog = `{
  "vulnerabilities": [{
    "cveID": "CVE-2021-44228",
    "vulnerabilityName": "Apache Log4j2 RCE",
    "dateAdded": "2021-12-10",
    "requiredAction": "Apply updates per vendor instructions.",
    "dueDate": "2021-12-24",
    "knownRansomwareCampaignUse": "Known"
  }]
}`

func TestGenericCveUtils_NormalizeCveId(t *testing.T) {
	t.Run("valid id is normalized", func(t *testing.T) {
		cveId, err := genericcveutils.NormalizeCveId("  cve-2021-44228 ")
		require.NoError(t, err)
		require.EqualValues(t, "CVE-2021-44228", cveId)
	})

	t.Run("sequence number with more than 4 digits", func(t *testing.T) {
		cveId, err := genericcveutils.NormalizeCveId("CVE-2023-1234567")
		require.NoError(t, err)
		require.EqualValues(t, "CVE-2023-1234567", cveId)
	})

	t.Run("invalid id", func(t *testing.T) {
		_, err := genericcveutils.NormalizeCveId("CVE-21-1")
		require.ErrorIs(t, err, genericcveutils.ErrInvalidCveId)
	})

	t.Run("empty id", func(t *testing.T) {
		_, err := genericcveutils.NormalizeCveId("")
		require.Error(t, err)
	})
}

func TestGenericCveUtils_ParseCveRecord(t *testing.T) {
	t.Run("description, url and state", func(t *testing.T) {
		info, err := genericcveutils.ParseCveRecord([]byte(testCveRecord), "CVE-2021-44228")
		require.NoError(t, err)
		require.EqualValues(t, "PUBLISHED", info.State)
		require.EqualValues(t, "Log4j2 JNDI issue.", info.Description)
		require.EqualValues(t, "https://www.cve.org/CVERecord?id=CVE-2021-44228", info.Url)
	})

	t.Run("newer CVSS version of the ADP wins over the older one of the CNA", func(t *testing.T) {
		info, err := genericcveutils.ParseCveRecord([]byte(testCveRecord), "CVE-2021-44228")
		require.NoError(t, err)
		require.NotNil(t, info.Score)
		require.InDelta(t, 10.0, info.Score.Score, 0.001)
		require.EqualValues(t, "3.1", info.Score.Version)
		require.EqualValues(t, "CISA-ADP", info.Score.Source)
	})

	t.Run("affected version ranges", func(t *testing.T) {
		info, err := genericcveutils.ParseCveRecord([]byte(testCveRecord), "CVE-2021-44228")
		require.NoError(t, err)
		require.Len(t, info.Affected, 1)
		require.EqualValues(t, "Apache Log4j2", info.Affected[0].Name)
		require.EqualValues(t, []string{">= 2.0-beta9, < 2.3.1", ">= 2.4, < 2.12.2"}, info.Affected[0].Versions)
		require.EqualValues(t, "CVE.org", info.AffectedSource)
	})

	t.Run("rejected record", func(t *testing.T) {
		info, err := genericcveutils.ParseCveRecord([]byte(testRejectedRecord), "CVE-2099-0003")
		require.NoError(t, err)
		require.EqualValues(t, genericcveutils.StateRejected, info.State)
		require.EqualValues(t, "Duplicate of another CVE.", info.Description)
		require.Nil(t, info.Score)
	})

	t.Run("invalid JSON", func(t *testing.T) {
		_, err := genericcveutils.ParseCveRecord([]byte("not json"), "CVE-2099-0001")
		require.Error(t, err)
	})
}

func TestGenericCveUtils_ParseNvdResponse(t *testing.T) {
	t.Run("score prefers the newest CVSS version", func(t *testing.T) {
		nvd, err := genericcveutils.ParseNvdResponse([]byte(testNvdResponse), "CVE-2099-0002")
		require.NoError(t, err)
		require.NotNil(t, nvd.Score)
		require.InDelta(t, 9.8, nvd.Score.Score, 0.001)
		require.EqualValues(t, "CRITICAL", nvd.Score.Severity)
		require.EqualValues(t, "3.1", nvd.Score.Version)
		require.EqualValues(t, "NVD (nvd@nist.gov)", nvd.Score.Source)
	})

	t.Run("affected versions from the CPE match", func(t *testing.T) {
		nvd, err := genericcveutils.ParseNvdResponse([]byte(testNvdResponse), "CVE-2099-0002")
		require.NoError(t, err)
		require.Len(t, nvd.Affected, 1)
		require.EqualValues(t, "vendor product", nvd.Affected[0].Name)
		require.EqualValues(t, []string{">= 1.0, < 1.5", "2.0 beta1"}, nvd.Affected[0].Versions)
	})

	t.Run("CVE not in the response", func(t *testing.T) {
		_, err := genericcveutils.ParseNvdResponse([]byte(testNvdResponse), "CVE-2099-9999")
		require.ErrorIs(t, err, genericcveutils.ErrCveNotFound)
	})
}

func TestGenericCveUtils_ApplyNvdFallback(t *testing.T) {
	t.Run("fills missing score and affected versions", func(t *testing.T) {
		info := &genericcveutils.Information{Id: "CVE-2099-0002", Affected: []genericcveutils.AffectedProduct{}}
		nvd, err := genericcveutils.ParseNvdResponse([]byte(testNvdResponse), "CVE-2099-0002")
		require.NoError(t, err)

		info.ApplyNvdFallback(nvd)

		require.NotNil(t, info.Score)
		require.Len(t, info.Affected, 1)
		require.EqualValues(t, "NVD (CPE configurations)", info.AffectedSource)
	})

	t.Run("does not overwrite existing data", func(t *testing.T) {
		info, err := genericcveutils.ParseCveRecord([]byte(testCveRecord), "CVE-2021-44228")
		require.NoError(t, err)
		nvd, err := genericcveutils.ParseNvdResponse([]byte(testNvdResponse), "CVE-2099-0002")
		require.NoError(t, err)

		info.ApplyNvdFallback(nvd)

		require.InDelta(t, 10.0, info.Score.Score, 0.001)
		require.EqualValues(t, "CVE.org", info.AffectedSource)
	})
}

func TestGenericCveUtils_ParseKevCatalog(t *testing.T) {
	t.Run("listed", func(t *testing.T) {
		kev, err := genericcveutils.ParseKevCatalog([]byte(testKevCatalog), "CVE-2021-44228")
		require.NoError(t, err)
		require.True(t, kev.Listed)
		require.EqualValues(t, "2021-12-10", kev.DateAdded)
		require.EqualValues(t, "2021-12-24", kev.DueDate)
	})

	t.Run("not listed", func(t *testing.T) {
		kev, err := genericcveutils.ParseKevCatalog([]byte(testKevCatalog), "CVE-2099-0001")
		require.NoError(t, err)
		require.False(t, kev.Listed)
	})
}

func TestGenericCveUtils_Format(t *testing.T) {
	info, err := genericcveutils.ParseCveRecord([]byte(testCveRecord), "CVE-2021-44228")
	require.NoError(t, err)

	kev, err := genericcveutils.ParseKevCatalog([]byte(testKevCatalog), "CVE-2021-44228")
	require.NoError(t, err)
	info.Kev = kev

	t.Run("human", func(t *testing.T) {
		text, err := genericcveutils.FormatHuman(info)
		require.NoError(t, err)
		require.Contains(t, text, "CVE-2021-44228  [PUBLISHED]")
		require.Contains(t, text, "https://www.cve.org/CVERecord?id=CVE-2021-44228")
		require.Contains(t, text, "10.0 CRITICAL (CVSS 3.1, source: CISA-ADP)")
		require.Contains(t, text, "YES - listed in CISA KEV")
		require.Contains(t, text, "Apache Log4j2: >= 2.0-beta9, < 2.3.1; >= 2.4, < 2.12.2")
	})

	t.Run("human output shortens long descriptions", func(t *testing.T) {
		long := *info
		long.Description = strings.Repeat("word ", 500)

		text, err := genericcveutils.FormatHuman(&long)
		require.NoError(t, err)
		require.Contains(t, text, " ...")
		require.Less(t, len(text), 1500)
	})

	t.Run("human without score and version data", func(t *testing.T) {
		empty := &genericcveutils.Information{Id: "CVE-2099-0001", State: "PUBLISHED", Url: "u", Description: "d"}

		text, err := genericcveutils.FormatHuman(empty)
		require.NoError(t, err)
		require.Contains(t, text, "n/a (not scored yet)")
		require.Contains(t, text, "n/a (no version data available)")
		require.Contains(t, text, "unknown")
	})

	t.Run("json", func(t *testing.T) {
		text, err := genericcveutils.FormatJson(info)
		require.NoError(t, err)
		require.Contains(t, text, `"id": "CVE-2021-44228"`)
		require.Contains(t, text, `"listed": true`)
	})

	t.Run("nil", func(t *testing.T) {
		_, err := genericcveutils.FormatHuman(nil)
		require.Error(t, err)

		_, err = genericcveutils.FormatJson(nil)
		require.Error(t, err)
	})
}
