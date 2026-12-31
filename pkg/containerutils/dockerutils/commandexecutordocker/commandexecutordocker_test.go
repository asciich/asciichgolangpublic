package commandexecutordocker_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/commandexecutordocker"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/dockeroptions"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

func getRunOptions(t *testing.T, containerName string) *dockeroptions.DockerRunContainerOptions {
	t.Helper()

	runOptions := &dockeroptions.DockerRunContainerOptions{
		Command: []string{"sleep", "300"},
	}

	require.NoError(t, runOptions.SetName(containerName))
	require.NoError(t, runOptions.SetImageName("alpine:latest"))

	return runOptions
}

func Test_RunContainer(t *testing.T) {
	t.Run("nil commandExecutor", func(t *testing.T) {
		ctx := getCtx()

		container, err := commandexecutordocker.RunContainer(ctx, nil, getRunOptions(t, "test-run-container-nil-executor"))
		require.Error(t, err)
		require.Nil(t, container)
	})

	t.Run("nil runOptions", func(t *testing.T) {
		ctx := getCtx()

		container, err := commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), nil)
		require.Error(t, err)
		require.Nil(t, container)
	})

	t.Run("runOptions without name", func(t *testing.T) {
		ctx := getCtx()

		runOptions := &dockeroptions.DockerRunContainerOptions{
			Command: []string{"sleep", "300"},
		}
		require.NoError(t, runOptions.SetImageName("alpine:latest"))

		container, err := commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), runOptions)
		require.Error(t, err)
		require.Nil(t, container)
	})

	t.Run("runOptions without image name", func(t *testing.T) {
		ctx := getCtx()

		runOptions := &dockeroptions.DockerRunContainerOptions{
			Command: []string{"sleep", "300"},
		}
		require.NoError(t, runOptions.SetName("test-run-container-no-image"))

		container, err := commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), runOptions)
		require.Error(t, err)
		require.Nil(t, container)
	})

	t.Run("start container", func(t *testing.T) {
		ctx := getCtx()
		const containerName = "test-run-container-start"

		docker, err := commandexecutordocker.GetLocalCommandExecutorDocker()
		require.NoError(t, err)

		defer docker.RemoveContainer(ctx, containerName, &dockeroptions.RemoveOptions{Force: true})

		// Ensure a clean start independent of leftovers from previous runs.
		err = docker.RemoveContainer(ctx, containerName, &dockeroptions.RemoveOptions{Force: true})
		require.NoError(t, err)

		container, err := commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), getRunOptions(t, containerName))
		require.NoError(t, err)
		require.NotNil(t, container)

		exists, err := container.Exists(ctx)
		require.NoError(t, err)
		require.True(t, exists)

		cmdContainer, ok := container.(*commandexecutordocker.CommandExecutorDockerContainer)
		require.True(t, ok)

		name, err := cmdContainer.GetName()
		require.NoError(t, err)
		require.EqualValues(t, containerName, name)

		isRunning, err := cmdContainer.IsRunning(ctx)
		require.NoError(t, err)
		require.True(t, isRunning)
	})

	t.Run("commands can be executed in the started container", func(t *testing.T) {
		ctx := getCtx()
		const containerName = "test-run-container-exec"

		docker, err := commandexecutordocker.GetLocalCommandExecutorDocker()
		require.NoError(t, err)

		defer docker.RemoveContainer(ctx, containerName, &dockeroptions.RemoveOptions{Force: true})

		container, err := commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), getRunOptions(t, containerName))
		require.NoError(t, err)

		cmdContainer, ok := container.(*commandexecutordocker.CommandExecutorDockerContainer)
		require.True(t, ok)

		stdout, err := cmdContainer.RunCommandAndGetStdoutAsString(ctx, &parameteroptions.RunCommandOptions{
			Command: []string{"echo", "hello"},
		})
		require.NoError(t, err)
		require.EqualValues(t, "hello", strings.TrimSpace(stdout))
	})

	t.Run("an already existing container with the same name is replaced", func(t *testing.T) {
		ctx := getCtx()
		const containerName = "test-run-container-replace"

		docker, err := commandexecutordocker.GetLocalCommandExecutorDocker()
		require.NoError(t, err)

		defer docker.RemoveContainer(ctx, containerName, &dockeroptions.RemoveOptions{Force: true})

		for range 2 {
			container, err := commandexecutordocker.RunContainer(ctx, commandexecutorbashoo.Bash(), getRunOptions(t, containerName))
			require.NoError(t, err)

			cmdContainer, ok := container.(*commandexecutordocker.CommandExecutorDockerContainer)
			require.True(t, ok)

			isRunning, err := cmdContainer.IsRunning(ctx)
			require.NoError(t, err)
			require.True(t, isRunning)
		}

		names, err := docker.ListContainerNames(ctx)
		require.NoError(t, err)

		count := 0
		for _, name := range names {
			if name == containerName {
				count++
			}
		}
		require.Equal(t, 1, count)
	})
}
