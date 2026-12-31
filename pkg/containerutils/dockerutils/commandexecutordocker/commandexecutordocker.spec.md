# commandexecutordocker specifications

## Implementation

- The `RunContainer(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, runOptions *dockeroptions.DockerRunContainerOptions) (startedContainer containerinterfaces.Container, err error)` is a convencience function to directly start a container on whatever host the commandExecutor points to.
