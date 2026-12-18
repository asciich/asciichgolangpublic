package exoscalednscmd

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/cloudutils/exoscaleutils/exoscalegeneric"
	"github.com/asciich/asciichgolangpublic/pkg/cloudutils/exoscaleutils/exoscalenativeclient"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/datetime/durationparser"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewCreateRecordWithPublicIp() *cobra.Command {
	const short = "Create DNS domain records with the current public IP. Useful for creating or updating dynamic DNS entries when the public IP changes from time to time."

	cmd := &cobra.Command{
		Use:   "create-record-with-public-ip",
		Short: short,
		Long: short + `

To create or update the record "dynamic.example.com" use:
	` + os.Args[0] + ` cloud exoscale exoscale dns create-record-with-public-ip --domain="example.com" --record="dynamic"

To create or update multiple records ("dynamic.example.com" and "home.example.com") with the same IP use:
	` + os.Args[0] + ` cloud exoscale exoscale dns create-record-with-public-ip --domain="example.com" --record="dynamic" --record="home"
	` + os.Args[0] + ` cloud exoscale exoscale dns create-record-with-public-ip --domain="example.com" --record="dynamic,home"

To keep the records up to date as dynamic DNS client (stop with Ctrl+C) use:
	` + os.Args[0] + ` cloud exoscale exoscale dns create-record-with-public-ip --domain="example.com" --record="dynamic" --interval=5m

Credentials are taken from env vars '` + exoscalegeneric.ENV_VAR_EXOSCALE_API_KEY + `' and '` + exoscalegeneric.ENV_VAR_EXOSCALE_API_SECRET + `'
`,
		Run: func(cmd *cobra.Command, args []string) {
			// Cancelled on Ctrl+C or SIGTERM so the interval mode can stop cleanly.
			ctx, stop := signal.NotifyContext(contextutils.GetVerbosityContextByCobraCmd(cmd), os.Interrupt, syscall.SIGTERM)
			defer stop()

			domain := mustutils.Must(cmd.Flags().GetString("domain"))
			if domain == "" {
				logging.LogFatal("Please specify --domain.")
			}

			records := mustutils.Must(cmd.Flags().GetStringSlice("record"))
			if len(records) == 0 {
				logging.LogFatal("Please specify at least one --record.")
			}

			interval := mustutils.Must(cmd.Flags().GetString("interval"))

			client := mustutils.Must(exoscalenativeclient.NewNativeClientFromEnvVars(ctx))
			if interval == "" {
				mustutils.Must0(exoscalenativeclient.CreateDnsDomainRecordsWithCurrentPublicAddress(ctx, client, domain, records))
			} else {
				sleepDuration := mustutils.Must(durationparser.ToSecondsAsTimeDuration(interval))

				mustutils.Must0(exoscalenativeclient.KeepDnsDomainRecordsUpToDateWithCurrentPublicAddress(ctx, client, domain, records, *sleepDuration))
			}

			logging.LogGoodByCtxf(ctx, "Create Exoscale DNS domain records %v of domain '%s' with current public IP address finished.", records, domain)
		},
	}

	cmd.Flags().String("domain", "", "The domain where the records should be created.")
	cmd.Flags().StringSlice("record", []string{}, "Name of the record to create. Can be given multiple times or as comma separated list. All records get the same IP address.")
	cmd.Flags().String("interval", "", "If set this command repeatedly evaluates the current public IP address and updates the records until stopped with Ctrl+C. Useful for keeping the records up to date when the public IP address changes.")

	return cmd
}
