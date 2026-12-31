package commandexecutordocker_test

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/commandexecutordocker"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/dockeroptions"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// This example starts a container on the host the command executor points to.
//
// Here the bash command executor is used, which means localhost.
// Any other command executor (e.g. an SSH connection to a remote host) can be used in the same way.
//
// The example needs a running docker daemon and is executed by "go test".
// The image is pulled in the TestMain of this package so the output of "docker pull" does not end up in the output of this example.
func ExampleRunContainer() {
	ctx := contextutils.ContextVerbose()

	// Describe the container to start:
	runOptions := &dockeroptions.DockerRunContainerOptions{
		Command: []string{"sleep", "300"},
	}
	mustutils.Must0(runOptions.SetName("example-run-container"))
	mustutils.Must0(runOptions.SetImageName("alpine:latest"))

	// Start the container on the host of the command executor:
	container := mustutils.Must(commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), runOptions))

	// Clean up the container at the end:
	defer container.Remove(ctx, &dockeroptions.RemoveOptions{Force: true})

	exists := mustutils.Must(container.Exists(ctx))
	fmt.Printf("Container exists: %v\n", exists)

	// Output:
	// Container exists: true
}
