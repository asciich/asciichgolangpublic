package cveutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils"
)

// Get the information of a CVE.
//
// No "Output" comment is used since the result depends on the network and the current data of CVE.org, NVD and CISA.
func ExampleGetInformation() {
	ctx := context.Background()

	// Use nil as options for the default behavior:
	// CVE.org first, NVD as fallback and a check against the CISA KEV catalog.
	info := mustutils.Must(cveutils.GetInformation(ctx, "CVE-2021-44228", nil))

	fmt.Println(info.Url)
	fmt.Println(info.Description)

	if info.Score != nil {
		fmt.Printf("%.1f %s\n", info.Score.Score, info.Score.Severity)
	}

	if info.Kev != nil && info.Kev.Listed {
		fmt.Println("Known to be exploited.")
	}

	for _, affected := range info.Affected {
		fmt.Println(affected.Name, affected.Versions)
	}
}
