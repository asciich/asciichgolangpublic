package genericcveutils

import (
	"encoding/json"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Subset of the NVD CVE API 2.0 response needed by this package.
type nvdResponse struct {
	Vulnerabilities []struct {
		Cve nvdCve `json:"cve"`
	} `json:"vulnerabilities"`
}

type nvdCve struct {
	Id      string `json:"id"`
	Metrics struct {
		CvssMetricV40 []nvdMetric `json:"cvssMetricV40"`
		CvssMetricV31 []nvdMetric `json:"cvssMetricV31"`
		CvssMetricV30 []nvdMetric `json:"cvssMetricV30"`
		CvssMetricV2  []nvdMetric `json:"cvssMetricV2"`
	} `json:"metrics"`
	Configurations []struct {
		Nodes []nvdNode `json:"nodes"`
	} `json:"configurations"`
}

type nvdMetric struct {
	Source   string   `json:"source"`
	Type     string   `json:"type"`
	CvssData cvssData `json:"cvssData"`

	// CVSS v2 has the severity on the metric itself and not in cvssData.
	BaseSeverity string `json:"baseSeverity"`
}

type nvdNode struct {
	Operator string         `json:"operator"`
	Negate   bool           `json:"negate"`
	CpeMatch []nvdCpeMatch `json:"cpeMatch"`
}

type nvdCpeMatch struct {
	Vulnerable            bool   `json:"vulnerable"`
	Criteria              string `json:"criteria"`
	VersionStartIncluding string `json:"versionStartIncluding"`
	VersionStartExcluding string `json:"versionStartExcluding"`
	VersionEndIncluding   string `json:"versionEndIncluding"`
	VersionEndExcluding   string `json:"versionEndExcluding"`
}

// The relevant data of an NVD record.
type NvdInformation struct {
	// Nil if the NVD has no score (yet).
	Score *Score

	Affected []AffectedProduct
}

// Parses the response of the NVD CVE API 2.0. The cveId must be normalized by NormalizeCveId.
// An error wrapping ErrCveNotFound is returned if the response does not contain the CVE.
func ParseNvdResponse(data []byte, cveId string) (*NvdInformation, error) {
	if len(data) == 0 {
		return nil, tracederrors.TracedErrorf("The NVD response for '%s' is empty.", cveId)
	}

	var response nvdResponse
	err := json.Unmarshal(data, &response)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to parse the NVD response for '%s': %w", cveId, err)
	}

	for _, vulnerability := range response.Vulnerabilities {
		cve := vulnerability.Cve
		if !strings.EqualFold(cve.Id, cveId) {
			continue
		}

		ret := &NvdInformation{
			Score:    getNvdScore(cve),
			Affected: []AffectedProduct{},
		}

		for _, configuration := range cve.Configurations {
			for _, node := range configuration.Nodes {
				if node.Negate {
					continue
				}

				for _, match := range node.CpeMatch {
					// "vulnerable: false" marks a required platform and not an affected product.
					if !match.Vulnerable {
						continue
					}

					parts := splitCpe(match.Criteria)
					if len(parts) < 6 {
						continue
					}

					update := ""
					if len(parts) > 6 {
						update = parts[6]
					}

					ret.Affected = addAffected(
						ret.Affected,
						strings.TrimSpace(parts[3]+" "+parts[4]),
						formatNvdRange(match, parts[5], update),
					)
				}
			}
		}

		return ret, nil
	}

	return nil, tracederrors.TracedErrorf("'%s' is not contained in the NVD response: %w", cveId, ErrCveNotFound)
}

// Best CVSS version first. For the same version the entry of type "Primary" wins.
func getNvdScore(cve nvdCve) *Score {
	levels := [][]nvdMetric{
		cve.Metrics.CvssMetricV40,
		cve.Metrics.CvssMetricV31,
		cve.Metrics.CvssMetricV30,
		cve.Metrics.CvssMetricV2,
	}

	for i, metrics := range levels {
		metric := pickNvdMetric(metrics)
		if metric == nil {
			continue
		}

		source := "NVD"
		if metric.Source != "" {
			source = "NVD (" + metric.Source + ")"
		}

		return &Score{
			Score:    *metric.CvssData.BaseScore,
			Severity: nameOrDefault(metric.CvssData.BaseSeverity, metric.BaseSeverity),
			Version:  nameOrDefault(metric.CvssData.Version, cvssVersions[i]),
			Vector:   metric.CvssData.VectorString,
			Source:   source,
		}
	}

	return nil
}

func pickNvdMetric(metrics []nvdMetric) *nvdMetric {
	for i := range metrics {
		if strings.EqualFold(metrics[i].Type, "Primary") && metrics[i].CvssData.BaseScore != nil {
			return &metrics[i]
		}
	}

	for i := range metrics {
		if metrics[i].CvssData.BaseScore != nil {
			return &metrics[i]
		}
	}

	return nil
}

// Splits a CPE 2.3 formatted string at ':'. Escaped colons ("\:") are kept as part of the value.
func splitCpe(criteria string) []string {
	ret := []string{}

	var current strings.Builder
	escaped := false

	for _, r := range criteria {
		switch {
		case escaped:
			current.WriteRune(r)
			escaped = false
		case r == '\\':
			escaped = true
		case r == ':':
			ret = append(ret, current.String())
			current.Reset()
		default:
			current.WriteRune(r)
		}
	}

	return append(ret, current.String())
}

// Builds the version range from the CPE match fields versionStartIncluding, versionStartExcluding,
// versionEndIncluding and versionEndExcluding. Without any of them the version of the CPE is used.
func formatNvdRange(match nvdCpeMatch, cpeVersion string, cpeUpdate string) string {
	parts := []string{}

	if match.VersionStartIncluding != "" {
		parts = append(parts, ">= "+match.VersionStartIncluding)
	}

	if match.VersionStartExcluding != "" {
		parts = append(parts, "> "+match.VersionStartExcluding)
	}

	if match.VersionEndIncluding != "" {
		parts = append(parts, "<= "+match.VersionEndIncluding)
	}

	if match.VersionEndExcluding != "" {
		parts = append(parts, "< "+match.VersionEndExcluding)
	}

	if len(parts) > 0 {
		return strings.Join(parts, ", ")
	}

	switch cpeVersion {
	case "", "*":
		return "all versions"
	case "-":
		return "n/a (version not applicable)"
	}

	if cpeUpdate != "" && cpeUpdate != "*" && cpeUpdate != "-" {
		return cpeVersion + " " + cpeUpdate
	}

	return cpeVersion
}
