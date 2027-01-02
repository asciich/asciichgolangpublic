package generatecmd

import (
	"context"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/barcodeutils/qrcodeutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

// Adds the contact flags shared by the vcard and mecard commands.
func addContactFlags(cmd *cobra.Command) {
	cmd.Flags().String("first-name", "", "First name of the contact")
	cmd.Flags().String("last-name", "", "Last name of the contact")
	cmd.Flags().String("organization", "", "Organization of the contact")
	cmd.Flags().String("title", "", "Title of the contact (vcard only, ignored by mecard)")
	cmd.Flags().String("phone", "", "Phone number of the contact")
	cmd.Flags().String("email", "", "Email address of the contact")
	cmd.Flags().String("url", "", "URL of the contact. Missing scheme defaults to 'https'.")
	cmd.Flags().String("address", "", "Address of the contact as one line")
	cmd.Flags().String("note", "", "Note of the contact")
}

// Reads the contact flags added by addContactFlags.
func getContactByFlags(ctx context.Context, cmd *cobra.Command) *qrcodeutils.Contact {
	rawUrl := mustutils.Must(cmd.Flags().GetString("url"))

	contactUrl := ""
	if rawUrl != "" {
		contactUrl = mustutils.Must(urlsutils.ParseUrlAsString(ctx, rawUrl, qrcodeutils.GetUrlParseOptions()))
	}

	return &qrcodeutils.Contact{
		FirstName:    mustutils.Must(cmd.Flags().GetString("first-name")),
		LastName:     mustutils.Must(cmd.Flags().GetString("last-name")),
		Organization: mustutils.Must(cmd.Flags().GetString("organization")),
		Title:        mustutils.Must(cmd.Flags().GetString("title")),
		Phone:        mustutils.Must(cmd.Flags().GetString("phone")),
		Email:        mustutils.Must(cmd.Flags().GetString("email")),
		Url:          contactUrl,
		Address:      mustutils.Must(cmd.Flags().GetString("address")),
		Note:         mustutils.Must(cmd.Flags().GetString("note")),
	}
}
