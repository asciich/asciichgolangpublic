package cvecmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/cveutilsoptions"
	"github.com/asciich/asciichgolangpublic/pkg/securityutils/cveutils/genericcveutils"
)

func NewGetInformationCmd() *cobra.Command {
	const short = "Get information about a CVE: details URL, short description, score, affected versions and CISA KEV status."

	cmd := &cobra.Command{
		Use:   "get-information <CVE-ID>",
		Short: short,
		Long: short + `

The CVE.org record is the primary source. The NVD is used as fallback if the
CVE.org record has no score or no affected versions.
Set the environment variable NVD_API_KEY to get higher rate limits at the NVD.

Usage:
    ` + os.Args[0] + ` security cve get-information <CVE-ID> [--json] [--skip-nvd] [--skip-kev]

Usage example:
    ` + os.Args[0] + ` security cve get-information CVE-2021-44228
    ` + os.Args[0] + ` security cve get-information CVE-2021-44228 --json
`,
		Args: cobra.ExactArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			asJson := mustutils.Must(cmd.Flags().GetBool("json"))
			skipNvd := mustutils.Must(cmd.Flags().GetBool("skip-nvd"))
			skipKev := mustutils.Must(cmd.Flags().GetBool("skip-kev"))

			info := mustutils.Must(cveutils.GetInformation(ctx, args[0], &cveutilsoptions.GetInformationOptions{
				NvdApiKey: os.Getenv("NVD_API_KEY"),
				SkipNvd:   skipNvd,
				SkipKev:   skipKev,
			}))

			if asJson {
				fmt.Print(mustutils.Must(genericcveutils.FormatJson(info)))
				return
			}

			fmt.Print(mustutils.Must(genericcveutils.FormatHuman(info)))
		},
	}

	cmd.Flags().Bool("json", false, "Print machine readable JSON instead of the human readable text.")
	cmd.Flags().Bool("skip-nvd", false, "Do not query the NVD, even if the CVE.org record has no score or no affected versions.")
	cmd.Flags().Bool("skip-kev", false, "Do not check the CISA Known Exploited Vulnerabilities (KEV) catalog.")

	return cmd
}
