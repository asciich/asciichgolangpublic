package osutils_test

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils"
)

// This example shows how to get the CPU architecture of the local machine.
//
// The architecture is evaluated natively without executing any external command.
// The returned value is either "amd64" or "arm64".
//
// There is no "// Output:" comment since the result depends on the machine running the example.
// It is therefore only compiled but not executed.
func ExampleGetCPUArchitecture() {
	// use a context with verbose output enabled:
	ctx := contextutils.ContextVerbose()

	arch := mustutils.Must(osutils.GetCPUArchitecture(ctx))

	fmt.Printf("The CPU architecture of this machine is '%s'.\n", arch)
}
