package registryutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils"
)

// Resolve image names to the newest version pinned image identifier.
//
//   - "ubuntu", "ubuntu:latest" and an older pinned tag like "ubuntu:24.10" return the same identifier,
//     since the newest release is wanted.
//   - A tag with prefix like "archlinux:base-20260419.0.517065" keeps its prefix "base-" and returns
//     the newest "archlinux:base-<version>".
//   - Images of a private registry like "harbor.example.com/ubuntu:latest" are supported as well.
//     The returned identifier contains the registry, e.g. "harbor.example.com/ubuntu:26.04".
func ExampleGetNewestVersionPinnedImageIdentifier() {
	ctx := context.Background()

	imageNames := []string{
		"ubuntu",
		"ubuntu:latest",
		"ubuntu:24.10",
		"archlinux:base-20260419.0.517065",
		"harbor.example.com/ubuntu:latest",
	}

	for _, imageName := range imageNames {
		identifier, err := registryutils.GetNewestVersionPinnedImageIdentifier(ctx, imageName)
		if err != nil {
			fmt.Printf("Error: %v\n", err)
			return
		}

		// The result depends on the current state of the registry,
		// e.g. "ubuntu:26.04", "archlinux:base-20261129.0.632636" or "harbor.example.com/ubuntu:26.04".
		fmt.Println(identifier)
	}
}
