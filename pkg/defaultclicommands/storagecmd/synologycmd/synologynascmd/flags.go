package synologynascmd

import (
	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/synologyutils/synologynasutils/synologynasutilsoptions"
)

// Adds the connection flags as persistent flags. All subcommands inherit them.
func addConnectionFlags(cmd *cobra.Command) {
	cmd.PersistentFlags().Bool("insecure", false, "Skip the TLS certificate verification. Needed for self-signed certificates or certificates not matching the IP/ hostname. Can also be enabled with the environment variable SYNOLOGY_NAS_INSECURE=true.")
	cmd.PersistentFlags().String("session", "", "Session type used to log in: 'Core' (administrators) or 'FileStation' (accounts which are not administrators). If not set 'Core' is tried first and 'FileStation' if 'Core' is rejected. Can also be set with the environment variable SYNOLOGY_NAS_SESSION.")
}

// Returns the connection options of the flags added by addConnectionFlags.
//
// Every command connecting to the NAS must hand these options to the library function.
func getConnectionOptions(cmd *cobra.Command) *synologynasutilsoptions.ConnectionOptions {
	return &synologynasutilsoptions.ConnectionOptions{
		Insecure: mustutils.Must(cmd.Flags().GetBool("insecure")),
		Session:  mustutils.Must(cmd.Flags().GetString("session")),
	}
}
