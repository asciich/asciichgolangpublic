package commandexecutordocker

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/containerinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/dockeroptions"
	"github.com/asciich/asciichgolangpublic/pkg/hostsutils/commandexecutorhost"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// RunContainer is a convenience function to directly start a container on whatever host the commandExecutor points to.
//
// The host can be localhost, a remote host reached over SSH, another container, ...
// Docker has to be installed on this host and the user of the commandExecutor needs the permission to use it.
//
// The container is started detached. If a container with the same name already exists it is killed and replaced.
// The image is pulled if it is not present on the host.
//
// No root privileges are required by this function itself.
func RunContainer(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, runOptions *dockeroptions.DockerRunContainerOptions) (startedContainer containerinterfaces.Container, err error) {
	if commandExecutor == nil {
		return nil, tracederrors.TracedErrorNil("commandExecutor")
	}

	if runOptions == nil {
		return nil, tracederrors.TracedErrorNil("runOptions")
	}

	containerName, err := runOptions.GetName()
	if err != nil {
		return nil, err
	}

	imageName, err := runOptions.GetImageName()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Run container '%s' using image '%s' started.", containerName, imageName)

	host, err := commandexecutorhost.GetCommandExecutorHostByCommandExecutor(commandExecutor)
	if err != nil {
		return nil, err
	}

	docker := NewCommandExecutorDocker()

	err = docker.SetHost(host)
	if err != nil {
		return nil, err
	}

	startedContainer, err = docker.RunContainer(ctx, runOptions)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Run container '%s' using image '%s' finished.", containerName, imageName)

	return startedContainer, nil
}
