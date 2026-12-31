# commandexecutordocker

The `commandexecutordocker` package implements docker operations (containers, images, volumes) using the [commandexecutor](../../../commandexecutor/README.md) and the `docker` CLI.
Since only shell commands are used, it works on localhost as well as on remote hosts (e.g. over SSH).

For the native implementation running on localhost only see [dockerutils](../README.md).

## Starting a container on any host

`RunContainer` is a convenience function to directly start a container on whatever host the command executor points to:

```go
package main

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/commandexecutordocker"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/dockeroptions"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

func main() {
	ctx := context.Background()

	runOptions := &dockeroptions.DockerRunContainerOptions{
		Command: []string{"sleep", "300"},
	}
	mustutils.Must0(runOptions.SetName("my-container"))
	mustutils.Must0(runOptions.SetImageName("alpine:latest"))

	container := mustutils.Must(commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), runOptions))
	defer container.Remove(ctx, &dockeroptions.RemoveOptions{Force: true})
}
```

- The image is pulled if it is not present on the host.
- An already existing container with the same name is killed and replaced.

## Examples

- [Example_RunContainer_test.go](Example_RunContainer_test.go): Start a container using `RunContainer`.

## Specifications

For specifications see [commandexecutordocker.spec.md](commandexecutordocker.spec.md)
