package smartutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/smartutils"
)

func ExampleListPhysicalDeviceNames() {
	ctx := context.Background()

	// The names are sorted alphabetically.
	names := mustutils.Must(smartutils.ListPhysicalDeviceNames(ctx))

	for _, name := range names {
		fmt.Printf("Physical device: /dev/%s\n", name)
	}
}
