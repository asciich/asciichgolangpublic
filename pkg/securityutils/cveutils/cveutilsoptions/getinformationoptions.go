package cveutilsoptions

import "time"

const (
	DefaultCveOrgApiUrl = "https://cveawg.mitre.org/api/cve"
	DefaultNvdApiUrl    = "https://services.nvd.nist.gov/rest/json/cves/2.0"
	DefaultKevUrl       = "https://www.cisa.gov/sites/default/files/feeds/known_exploited_vulnerabilities.json"
	DefaultTimeout      = 30 * time.Second
)

// Options for GetInformation. A nil pointer behaves like empty options: all defaults are used.
type GetInformationOptions struct {
	// Base URL of the CVE.org record API. The CVE id is appended. Defaults to DefaultCveOrgApiUrl.
	CveOrgApiUrl string

	// URL of the NVD CVE API 2.0. The query "?cveId=<id>" is appended. Defaults to DefaultNvdApiUrl.
	NvdApiUrl string

	// URL of the CISA KEV JSON feed. Defaults to DefaultKevUrl.
	KevUrl string

	// Optional NVD API key. It is sent as "apiKey" header and gives higher rate limits.
	NvdApiKey string

	// Do not query the NVD, even if the CVE.org record has no score or no affected versions.
	SkipNvd bool

	// Do not check the CISA KEV catalog.
	SkipKev bool

	// Timeout per HTTP request. Defaults to DefaultTimeout.
	Timeout time.Duration
}

func (g *GetInformationOptions) GetCveOrgApiUrl() string {
	if g == nil || g.CveOrgApiUrl == "" {
		return DefaultCveOrgApiUrl
	}

	return g.CveOrgApiUrl
}

func (g *GetInformationOptions) GetNvdApiUrl() string {
	if g == nil || g.NvdApiUrl == "" {
		return DefaultNvdApiUrl
	}

	return g.NvdApiUrl
}

func (g *GetInformationOptions) GetKevUrl() string {
	if g == nil || g.KevUrl == "" {
		return DefaultKevUrl
	}

	return g.KevUrl
}

func (g *GetInformationOptions) GetNvdApiKey() string {
	if g == nil {
		return ""
	}

	return g.NvdApiKey
}

func (g *GetInformationOptions) IsNvdSkipped() bool {
	return g != nil && g.SkipNvd
}

func (g *GetInformationOptions) IsKevSkipped() bool {
	return g != nil && g.SkipKev
}

func (g *GetInformationOptions) GetTimeout() time.Duration {
	if g == nil || g.Timeout <= 0 {
		return DefaultTimeout
	}

	return g.Timeout
}
