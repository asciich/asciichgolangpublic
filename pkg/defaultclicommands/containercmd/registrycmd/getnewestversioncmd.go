package registrycmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func NewGetNewestVersionPinnedImageIdentifierCmd() *cobra.Command {
	const short = "Get the newest version pinned identifier of a container image."

	cmd := &cobra.Command{
		Use:   "get-newest-version-pinned-image-identifier <image>",
		Short: short,
		Long: short + `

A tag is version pinned if it consists of an optional prefix followed by a version,
e.g. '26.04' or 'base-20260419.0.517065'.

Without a tag, with the tag 'latest' or with a version only tag like '24.10' the newest
version pinned identifier of the image is printed.
If the tag has a prefix like 'base-' the prefix is preserved and the newest
version with the same prefix is printed.
'latest' is never returned.

Docker Hub and private registries implementing the registry HTTP API v2 are supported.
Private registries are accessed anonymously (including anonymous bearer tokens of public
Harbor projects). Repositories requiring credentials are not supported.

Usage:
    ` + os.Args[0] + ` container registry get-newest-version-pinned-image-identifier <image>

Usage examples:
    ` + os.Args[0] + ` container registry get-newest-version-pinned-image-identifier ubuntu
    ` + os.Args[0] + ` container registry get-newest-version-pinned-image-identifier ubuntu:latest
    ` + os.Args[0] + ` container registry get-newest-version-pinned-image-identifier ubuntu:24.10
    ` + os.Args[0] + ` container registry get-newest-version-pinned-image-identifier archlinux:base-20260419.0.517065
    ` + os.Args[0] + ` container registry get-newest-version-pinned-image-identifier harbor.example.com/project/ubuntu:latest
`,
		Run: func(cmd *cobra.Command, args []string) {
			ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

			if len(args) != 1 {
				logging.LogFatal("Please specify exactly one image name.")
			}

			identifier := mustutils.Must(
				registryutils.GetNewestVersionPinnedImageIdentifier(ctx, args[0]),
			)

			// Print only the identifier to stdout so the output can be used in scripts.
			fmt.Println(identifier)
		},
	}

	return cmd
}
