package cveutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/cveutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/genericcveutils"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/nativecveutils"
)

// Information about a single CVE.
type Information = genericcveutils.Information

// GetInformation returns the details URL, description, score, affected versions and CISA KEV status of a CVE.
//
// The CVE.org record is the primary source. The NVD is used as fallback if the
// CVE.org record contains no score or no affected versions.
//
// This is the convenience function delegating to the native implementation.
func GetInformation(ctx context.Context, cveId string, options *cveutilsoptions.GetInformationOptions) (*Information, error) {
	return nativecveutils.GetInformation(ctx, cveId, options)
}
