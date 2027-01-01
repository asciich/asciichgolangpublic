package genericcveutils

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Template of the human readable details page of a CVE.
const CveOrgRecordUrlTemplate = "https://www.cve.org/CVERecord?id=%s"

// State of a rejected CVE.
const StateRejected = "REJECTED"

var (
	// Returned (wrapped) if the given CVE id has an invalid format.
	ErrInvalidCveId = errors.New("invalid CVE id")

	// Returned (wrapped) if the CVE does not exist or is not public yet.
	ErrCveNotFound = errors.New("CVE not found")
)

var cveIdRegex = regexp.MustCompile(`^CVE-\d{4}-\d{4,}$`)

// The CVSS score of a CVE.
type Score struct {
	Score    float64 `json:"score"`
	Severity string  `json:"severity,omitempty"`
	Version  string  `json:"version"`
	Vector   string  `json:"vector,omitempty"`
	Source   string  `json:"source"`
}

// A product and its affected versions.
//
// Versions, fixed versions and git commit ranges are kept apart:
// Some CNAs (e.g. the Linux kernel) publish git commit ranges in addition to the readable versions.
// The commit ranges are precise but not human readable.
type AffectedProduct struct {
	Name string `json:"name"`

	// Readable affected versions or version ranges, e.g. ">= 2.0, < 2.3.1".
	Versions []string `json:"versions"`

	// Versions in which the issue is fixed (or which are not affected), e.g. "5.10.252".
	FixedIn []string `json:"fixedIn,omitempty"`

	// Affected git commit ranges (introducing commit to fixing commit). Not human readable.
	CommitRanges []string `json:"commitRanges,omitempty"`
}

// True if the product has affected versions or affected commit ranges.
func (a AffectedProduct) hasAffectedData() bool {
	return len(a.Versions) > 0 || len(a.CommitRanges) > 0
}

// The status of a CVE in the CISA Known Exploited Vulnerabilities (KEV) catalog.
type KevStatus struct {
	Listed                     bool   `json:"listed"`
	VulnerabilityName          string `json:"vulnerabilityName,omitempty"`
	DateAdded                  string `json:"dateAdded,omitempty"`
	DueDate                    string `json:"dueDate,omitempty"`
	RequiredAction             string `json:"requiredAction,omitempty"`
	KnownRansomwareCampaignUse string `json:"knownRansomwareCampaignUse,omitempty"`
}

// All information collected for a single CVE.
type Information struct {
	Id          string `json:"id"`
	State       string `json:"state"`
	Url         string `json:"url"`
	Description string `json:"description"`

	// Nil if no score is available.
	Score *Score `json:"score"`

	Affected []AffectedProduct `json:"affected"`

	// Where the affected versions come from (e.g. "CVE.org" or "NVD (CPE configurations)").
	AffectedSource string `json:"affectedSource,omitempty"`

	// Nil if the KEV catalog was not checked or the lookup failed.
	// Non-nil with Listed=false if the CVE is checked and not listed.
	Kev *KevStatus `json:"kev"`

	// Non-fatal problems, e.g. a failed fallback lookup.
	Notes []string `json:"notes,omitempty"`
}

// Returns the upper case CVE id or an error wrapping ErrInvalidCveId if the format is invalid.
func NormalizeCveId(cveId string) (string, error) {
	ret := strings.ToUpper(strings.TrimSpace(cveId))

	if ret == "" {
		return "", tracederrors.TracedErrorEmptyString("cveId")
	}

	if !cveIdRegex.MatchString(ret) {
		return "", tracederrors.TracedErrorf("'%s' is not a valid CVE id. Expected format is 'CVE-YYYY-NNNN': %w", cveId, ErrInvalidCveId)
	}

	return ret, nil
}

// Returns the URL of the details page at cve.org. The id must be normalized by NormalizeCveId.
func GetCveOrgUrl(cveId string) string {
	return fmt.Sprintf(CveOrgRecordUrlTemplate, cveId)
}

// Returns true if at least one product has readable affected versions.
// Git commit ranges alone do not count since they are not readable for humans.
func (i *Information) HasReadableVersions() bool {
	if i == nil {
		return false
	}

	for _, product := range i.Affected {
		if len(product.Versions) > 0 {
			return true
		}
	}

	return false
}

// Uses the NVD data for everything the CVE.org record did not provide:
// The score is taken if there is none and the affected versions if there are no readable ones.
// Already existing data (e.g. git commit ranges) is kept and the NVD data is merged into it.
func (i *Information) ApplyNvdFallback(nvd *NvdInformation) {
	if i == nil || nvd == nil {
		return
	}

	if i.Score == nil && nvd.Score != nil {
		i.Score = nvd.Score
	}

	if !i.HasReadableVersions() && len(nvd.Affected) > 0 {
		hadData := len(i.Affected) > 0

		for _, product := range nvd.Affected {
			i.Affected = mergeAffected(i.Affected, product)
		}

		if hadData {
			i.AffectedSource = "CVE.org + NVD (CPE configurations)"
		} else {
			i.AffectedSource = "NVD (CPE configurations)"
		}
	}
}

// Appends all items which are not yet in the list.
func appendUnique(list []string, items ...string) []string {
	for _, item := range items {
		if !slices.Contains(list, item) {
			list = append(list, item)
		}
	}

	return list
}

// Merges the product into the list. If a product with the same name exists the values are added (unique, in order).
func mergeAffected(list []AffectedProduct, product AffectedProduct) []AffectedProduct {
	for i := range list {
		if list[i].Name != product.Name {
			continue
		}

		list[i].Versions = appendUnique(list[i].Versions, product.Versions...)
		list[i].FixedIn = appendUnique(list[i].FixedIn, product.FixedIn...)
		list[i].CommitRanges = appendUnique(list[i].CommitRanges, product.CommitRanges...)

		return list
	}

	return append(list, AffectedProduct{
		Name:         product.Name,
		Versions:     appendUnique([]string{}, product.Versions...),
		FixedIn:      appendUnique(nil, product.FixedIn...),
		CommitRanges: appendUnique(nil, product.CommitRanges...),
	})
}

// Adds the versions to the product with the given name (unique, in order). The product is created if needed.
func addAffected(list []AffectedProduct, name string, versions ...string) []AffectedProduct {
	return mergeAffected(list, AffectedProduct{Name: name, Versions: versions})
}
