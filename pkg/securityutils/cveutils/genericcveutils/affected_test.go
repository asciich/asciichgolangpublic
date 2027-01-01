package genericcveutils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/genericcveutils"
)

// Structure as published by the Linux kernel CNA: git ranges and semantic versions in separate entries.
const testKernelRecord = `{
  "cveMetadata": {"cveId": "CVE-2099-0004", "state": "PUBLISHED"},
  "containers": {"cna": {
    "providerMetadata": {"shortName": "Linux"},
    "descriptions": [{"lang": "en", "value": "A kernel issue."}],
    "affected": [
      {"vendor": "Linux", "product": "Linux", "defaultStatus": "unaffected", "versions": [
        {"version": "9fb9cbb1082d6b31fb45aa1a14432449a0df6cf1", "lessThan": "c540c1de02e9bc08a9880cee39a4757ef23365c9", "status": "affected", "versionType": "git"},
        {"version": "9fb9cbb1082d6b31fb45aa1a14432449a0df6cf1", "lessThan": "150100520016209a46a0419edc41d1c94ebc7f66", "status": "affected", "versionType": "git"}
      ]},
      {"vendor": "Linux", "product": "Linux", "defaultStatus": "unaffected", "versions": [
        {"version": "2.6.15", "status": "affected"},
        {"version": "5.10.252", "lessThanOrEqual": "5.10.*", "status": "unaffected", "versionType": "semver"},
        {"version": "6.19.4", "lessThanOrEqual": "6.19.*", "status": "unaffected", "versionType": "semver"},
        {"version": "7.0", "lessThanOrEqual": "*", "status": "unaffected", "versionType": "original_commit_for_fix"}
      ]}
    ]
  }}
}`

// Only git ranges, no readable versions.
const testGitOnlyRecord = `{
  "cveMetadata": {"cveId": "CVE-2099-0005", "state": "PUBLISHED"},
  "containers": {"cna": {
    "providerMetadata": {"shortName": "Linux"},
    "descriptions": [{"lang": "en", "value": "A kernel issue with git ranges only."}],
    "affected": [
      {"vendor": "Linux", "product": "Linux", "defaultStatus": "unaffected", "versions": [
        {"version": "9fb9cbb1082d6b31fb45aa1a14432449a0df6cf1", "lessThan": "c540c1de02e9bc08a9880cee39a4757ef23365c9", "status": "affected", "versionType": "git"}
      ]}
    ]
  }}
}`

const testDefaultAffectedRecord = `{
  "cveMetadata": {"cveId": "CVE-2099-0006", "state": "PUBLISHED"},
  "containers": {"cna": {
    "descriptions": [{"lang": "en", "value": "Everything is affected until fixed."}],
    "affected": [
      {"vendor": "Vendor", "product": "Product", "defaultStatus": "affected", "versions": [
        {"version": "2.1", "status": "unaffected"}
      ]}
    ]
  }}
}`

func TestGenericCveUtils_ParseCveRecord_KernelStyleVersions(t *testing.T) {
	info, err := genericcveutils.ParseCveRecord([]byte(testKernelRecord), "CVE-2099-0004")
	require.NoError(t, err)

	t.Run("entries of the same product are merged", func(t *testing.T) {
		require.Len(t, info.Affected, 1)
		require.EqualValues(t, "Linux Linux", info.Affected[0].Name)
	})

	t.Run("readable versions do not contain commit hashes", func(t *testing.T) {
		require.EqualValues(t, []string{"2.6.15"}, info.Affected[0].Versions)
	})

	t.Run("fixed versions are taken from the unaffected entries", func(t *testing.T) {
		require.EqualValues(t, []string{"5.10.252", "6.19.4", "7.0"}, info.Affected[0].FixedIn)
	})

	t.Run("git ranges are kept separately", func(t *testing.T) {
		require.Len(t, info.Affected[0].CommitRanges, 2)
		require.Contains(t, info.Affected[0].CommitRanges[0], "9fb9cbb1082d6b31fb45aa1a14432449a0df6cf1")
	})

	t.Run("human output is readable and hides the hashes", func(t *testing.T) {
		text, err := genericcveutils.FormatHuman(info)
		require.NoError(t, err)
		require.Contains(t, text, "affected: since 2.6.15")
		require.Contains(t, text, "fixed in: 5.10.252, 6.19.4, 7.0")
		require.Contains(t, text, "2 git commit range(s)")
		require.NotContains(t, text, "9fb9cbb1082d")
	})

	t.Run("json output contains the git ranges", func(t *testing.T) {
		text, err := genericcveutils.FormatJson(info)
		require.NoError(t, err)
		require.Contains(t, text, `"fixedIn"`)
		require.Contains(t, text, `"commitRanges"`)
		require.Contains(t, text, "9fb9cbb1082d6b31fb45aa1a14432449a0df6cf1")
	})
}

func TestGenericCveUtils_ParseCveRecord_DefaultStatusAffected(t *testing.T) {
	info, err := genericcveutils.ParseCveRecord([]byte(testDefaultAffectedRecord), "CVE-2099-0006")
	require.NoError(t, err)

	require.Len(t, info.Affected, 1)
	require.EqualValues(t, []string{"all versions except the fixed ones"}, info.Affected[0].Versions)
	require.EqualValues(t, []string{"2.1"}, info.Affected[0].FixedIn)
}

func TestGenericCveUtils_HasReadableVersions(t *testing.T) {
	t.Run("git ranges only are not readable", func(t *testing.T) {
		info, err := genericcveutils.ParseCveRecord([]byte(testGitOnlyRecord), "CVE-2099-0005")
		require.NoError(t, err)
		require.Len(t, info.Affected, 1)
		require.False(t, info.HasReadableVersions())
	})

	t.Run("versions are readable", func(t *testing.T) {
		info, err := genericcveutils.ParseCveRecord([]byte(testKernelRecord), "CVE-2099-0004")
		require.NoError(t, err)
		require.True(t, info.HasReadableVersions())
	})

	t.Run("nil", func(t *testing.T) {
		var info *genericcveutils.Information
		require.False(t, info.HasReadableVersions())
	})
}

func TestGenericCveUtils_ApplyNvdFallback_KeepsGitRanges(t *testing.T) {
	info, err := genericcveutils.ParseCveRecord([]byte(testGitOnlyRecord), "CVE-2099-0005")
	require.NoError(t, err)

	nvd, err := genericcveutils.ParseNvdResponse([]byte(testNvdResponse), "CVE-2099-0002")
	require.NoError(t, err)

	info.ApplyNvdFallback(nvd)

	t.Run("NVD products are added", func(t *testing.T) {
		require.Len(t, info.Affected, 2)
		require.True(t, info.HasReadableVersions())
		require.EqualValues(t, "CVE.org + NVD (CPE configurations)", info.AffectedSource)
	})

	t.Run("git ranges are kept", func(t *testing.T) {
		require.EqualValues(t, "Linux Linux", info.Affected[0].Name)
		require.Len(t, info.Affected[0].CommitRanges, 1)
	})
}
