package genericcveutils

import (
	"encoding/json"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type kevCatalog struct {
	Vulnerabilities []kevEntry `json:"vulnerabilities"`
}

type kevEntry struct {
	CveId                      string `json:"cveID"`
	VulnerabilityName          string `json:"vulnerabilityName"`
	DateAdded                  string `json:"dateAdded"`
	RequiredAction             string `json:"requiredAction"`
	DueDate                    string `json:"dueDate"`
	KnownRansomwareCampaignUse string `json:"knownRansomwareCampaignUse"`
}

// Searches the CISA KEV catalog (JSON feed) for the CVE. The cveId must be normalized by NormalizeCveId.
// The returned KevStatus is never nil on success. Listed is false if the CVE is not in the catalog.
func ParseKevCatalog(data []byte, cveId string) (*KevStatus, error) {
	if len(data) == 0 {
		return nil, tracederrors.TracedErrorf("The KEV catalog data is empty.")
	}

	var catalog kevCatalog
	err := json.Unmarshal(data, &catalog)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to parse the KEV catalog: %w", err)
	}

	for _, entry := range catalog.Vulnerabilities {
		if !strings.EqualFold(entry.CveId, cveId) {
			continue
		}

		return &KevStatus{
			Listed:                     true,
			VulnerabilityName:          entry.VulnerabilityName,
			DateAdded:                  entry.DateAdded,
			DueDate:                    entry.DueDate,
			RequiredAction:             entry.RequiredAction,
			KnownRansomwareCampaignUse: entry.KnownRansomwareCampaignUse,
		}, nil
	}

	return &KevStatus{Listed: false}, nil
}
