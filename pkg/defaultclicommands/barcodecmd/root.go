package barcodecmd

import (
	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/defaultclicommands/barcodecmd/qrcodecmd"
)

func NewBarcodeCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "barcode",
		Short: "1D and 2D barcode related commands.",
	}

	cmd.AddCommand(
		qrcodecmd.NewQrCodeCmd(),
	)

	return cmd
}