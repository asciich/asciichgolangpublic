package genericcveutils

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Subset of the CVE Record Format 5.x needed by this package.
type cveRecord struct {
	CveMetadata struct {
		CveId string `json:"cveId"`
		State string `json:"state"`
	} `json:"cveMetadata"`
	Containers struct {
		Cna cveContainer   `json:"cna"`
		Adp []cveContainer `json:"adp"`
	} `json:"containers"`
}

type cveContainer struct {
	ProviderMetadata struct {
		ShortName string `json:"shortName"`
	} `json:"providerMetadata"`
	Descriptions    []cveLangValue `json:"descriptions"`
	RejectedReasons []cveLangValue `json:"rejectedReasons"`
	Affected        []cveAffected  `json:"affected"`
	Metrics         []cveMetric    `json:"metrics"`
}

type cveLangValue struct {
	Lang  string `json:"lang"`
	Value string `json:"value"`
}

type cveAffected struct {
	Vendor        string       `json:"vendor"`
	Product       string       `json:"product"`
	PackageName   string       `json:"packageName"`
	DefaultStatus string       `json:"defaultStatus"`
	Versions      []cveVersion `json:"versions"`
}

type cveVersion struct {
	Version         string `json:"version"`
	Status          string `json:"status"`
	VersionType     string `json:"versionType"`
	LessThan        string `json:"lessThan"`
	LessThanOrEqual string `json:"lessThanOrEqual"`
}

type cveMetric struct {
	CvssV40 *cvssData `json:"cvssV4_0"`
	CvssV31 *cvssData `json:"cvssV3_1"`
	CvssV30 *cvssData `json:"cvssV3_0"`
	CvssV20 *cvssData `json:"cvssV2_0"`
}

// CVSS data as used by CVE.org and NVD.
type cvssData struct {
	Version      string   `json:"version"`
	VectorString string   `json:"vectorString"`
	BaseScore    *float64 `json:"baseScore"`
	BaseSeverity string   `json:"baseSeverity"`
}

// CVSS versions in order of preference. The index matches cveMetric.get.
var cvssVersions = []string{"4.0", "3.1", "3.0", "2.0"}

func (c cveMetric) get(level int) *cvssData {
	switch level {
	case 0:
		return c.CvssV40
	case 1:
		return c.CvssV31
	case 2:
		return c.CvssV30
	case 3:
		return c.CvssV20
	}

	return nil
}

type namedContainer struct {
	Name      string
	Container cveContainer
}

// Parses a CVE.org record (CVE Record Format 5.x). The cveId must be normalized by NormalizeCveId.
func ParseCveRecord(data []byte, cveId string) (*Information, error) {
	if len(data) == 0 {
		return nil, tracederrors.TracedErrorf("The CVE record data of '%s' is empty.", cveId)
	}

	var record cveRecord
	err := json.Unmarshal(data, &record)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to parse the CVE record of '%s': %w", cveId, err)
	}

	ret := &Information{
		Id:       cveId,
		State:    strings.ToUpper(record.CveMetadata.State),
		Url:      GetCveOrgUrl(cveId),
		Affected: []AffectedProduct{},
	}

	if ret.State == "" {
		ret.State = "UNKNOWN"
	}

	cna := record.Containers.Cna

	if ret.State == StateRejected {
		ret.Description = pickDescription(cna.RejectedReasons, "Rejected, no reason given.")
		return ret, nil
	}

	ret.Description = pickDescription(cna.Descriptions, "No description available.")

	containers := getNamedContainers(&record)
	ret.Score = getCveRecordScore(containers)

	ret.Affected = getCveRecordAffected(containers)
	if len(ret.Affected) > 0 {
		ret.AffectedSource = "CVE.org"
	}

	return ret, nil
}

// The CNA container first, followed by all ADP containers.
func getNamedContainers(record *cveRecord) []namedContainer {
	ret := []namedContainer{
		{Name: nameOrDefault(record.Containers.Cna.ProviderMetadata.ShortName, "CNA"), Container: record.Containers.Cna},
	}

	for _, adp := range record.Containers.Adp {
		ret = append(ret, namedContainer{Name: nameOrDefault(adp.ProviderMetadata.ShortName, "ADP"), Container: adp})
	}

	return ret
}

func nameOrDefault(name string, defaultName string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return defaultName
	}

	return name
}

// Prefers English. Falls back to the first non empty entry.
func pickDescription(values []cveLangValue, fallback string) string {
	for _, value := range values {
		if strings.HasPrefix(strings.ToLower(value.Lang), "en") && strings.TrimSpace(value.Value) != "" {
			return strings.TrimSpace(value.Value)
		}
	}

	for _, value := range values {
		if strings.TrimSpace(value.Value) != "" {
			return strings.TrimSpace(value.Value)
		}
	}

	return fallback
}

// Best CVSS version first (v4.0, v3.1, v3.0, v2.0). For the same version the CNA wins over the ADPs.
func getCveRecordScore(containers []namedContainer) *Score {
	for level, defaultVersion := range cvssVersions {
		for _, container := range containers {
			for _, metric := range container.Container.Metrics {
				data := metric.get(level)
				if data == nil || data.BaseScore == nil {
					continue
				}

				return &Score{
					Score:    *data.BaseScore,
					Severity: data.BaseSeverity,
					Version:  nameOrDefault(data.Version, defaultVersion),
					Vector:   data.VectorString,
					Source:   container.Name,
				}
			}
		}
	}

	return nil
}

func getCveRecordAffected(containers []namedContainer) []AffectedProduct {
	ret := []AffectedProduct{}

	for _, container := range containers {
		for _, affected := range container.Container.Affected {
			product := getAffectedProduct(affected)
			if !product.hasAffectedData() {
				continue
			}

			ret = mergeAffected(ret, product)
		}
	}

	return ret
}

func getAffectedName(affected cveAffected) string {
	parts := []string{}

	for _, part := range []string{affected.Vendor, affected.Product} {
		part = strings.TrimSpace(part)
		if part != "" && !strings.EqualFold(part, "n/a") {
			parts = append(parts, part)
		}
	}

	if len(parts) > 0 {
		return strings.Join(parts, " ")
	}

	packageName := strings.TrimSpace(affected.PackageName)
	if packageName != "" {
		return packageName
	}

	return "unknown product"
}

// Splits the version entries of one "affected" entry into
//   - affected versions (readable),
//   - fixed / unaffected versions and
//   - affected git commit ranges (versionType "git").
func getAffectedProduct(affected cveAffected) AffectedProduct {
	ret := AffectedProduct{
		Name:     getAffectedName(affected),
		Versions: []string{},
	}

	for _, version := range affected.Versions {
		isGit := strings.EqualFold(version.VersionType, "git")

		switch strings.ToLower(version.Status) {
		case "affected":
			if isGit {
				ret.CommitRanges = appendUnique(ret.CommitRanges, formatCveVersion(version))
			} else {
				ret.Versions = appendUnique(ret.Versions, formatCveVersion(version))
			}
		case "unaffected":
			// Commits of the fix are not readable and not listed as fixed version.
			if !isGit {
				ret.FixedIn = appendUnique(ret.FixedIn, formatFixedVersion(version))
			}
		}
	}

	if len(ret.Versions) == 0 && len(ret.CommitRanges) == 0 && strings.EqualFold(affected.DefaultStatus, "affected") {
		if len(ret.FixedIn) > 0 {
			ret.Versions = []string{"all versions except the fixed ones"}
		} else {
			ret.Versions = []string{"all versions (no version details given)"}
		}
	}

	return ret
}

func isZeroVersion(version string) bool {
	switch strings.ToLower(version) {
	case "", "0", "unspecified", "n/a":
		return true
	}

	return false
}

// "*" or a branch wildcard like "5.10.*".
func isWildcardVersion(version string) bool {
	return version == "*" || strings.HasSuffix(version, ".*")
}

// Turns a version entry of the record into a readable range, e.g. ">= 2.0-beta9, < 2.3.1".
func formatCveVersion(version cveVersion) string {
	start := strings.TrimSpace(version.Version)

	var upper, operator string
	switch {
	case version.LessThan != "":
		upper, operator = version.LessThan, "<"
	case version.LessThanOrEqual != "":
		upper, operator = version.LessThanOrEqual, "<="
	default:
		if start == "" {
			return "unspecified"
		}

		return start
	}

	if upper == "*" {
		if isZeroVersion(start) {
			return "all versions"
		}

		return fmt.Sprintf(">= %s", start)
	}

	if isZeroVersion(start) {
		return fmt.Sprintf("%s %s", operator, upper)
	}

	return fmt.Sprintf(">= %s, %s %s", start, operator, upper)
}

// Formats an "unaffected" entry.
//
// Entries like {version: "5.10.252", lessThanOrEqual: "5.10.*"} mean "fixed in 5.10.252" and
// are reported as the plain version. Other ranges are reported as "unaffected <range>".
func formatFixedVersion(version cveVersion) string {
	start := strings.TrimSpace(version.Version)

	upper := version.LessThan
	if upper == "" {
		upper = version.LessThanOrEqual
	}

	if upper == "" || isWildcardVersion(upper) {
		if isZeroVersion(start) {
			return "all versions"
		}

		return start
	}

	return "unaffected " + formatCveVersion(version)
}
