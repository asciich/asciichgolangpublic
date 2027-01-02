package qrcodecmd

import "github.com/spf13/cobra"

func NewGenerateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "generate",
		Short: "Generate QR codes",
		// TODO implement. Default and only output for the moment is terminal
	}

	return cmd
}