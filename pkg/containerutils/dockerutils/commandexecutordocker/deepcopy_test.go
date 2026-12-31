package commandexecutordocker_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/commandexecutordocker"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/dockerinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

func getCommandExecutorDockerForDeepCopyTest(t *testing.T) *commandexecutordocker.CommandExecutorDocker {
	t.Helper()

	docker, err := commandexecutordocker.NewCommandExecutorDocker(commandexecutorexecoo.Exec())
	require.NoError(t, err)

	ret, ok := docker.(*commandexecutordocker.CommandExecutorDocker)
	require.True(t, ok)

	return ret
}

func Test_CommandExecutorDocker_GetDeepCopy(t *testing.T) {
	t.Run("copy is a distinct CommandExecutorDocker", func(t *testing.T) {
		original := getCommandExecutorDockerForDeepCopyTest(t)

		copied, ok := original.GetDeepCopy().(*commandexecutordocker.CommandExecutorDocker)
		require.True(t, ok)
		require.NotNil(t, copied)
		require.NotSame(t, original, copied)
	})

	t.Run("deep copy is available using the Docker interface", func(t *testing.T) {
		var docker dockerinterfaces.Docker = getCommandExecutorDockerForDeepCopyTest(t)

		copied := docker.GetDeepCopy()
		require.NotNil(t, copied)
		require.NotSame(t, docker, copied)
	})

	t.Run("wrapped command executor is deep copied", func(t *testing.T) {
		original := getCommandExecutorDockerForDeepCopyTest(t)

		copied, ok := original.GetDeepCopy().(*commandexecutordocker.CommandExecutorDocker)
		require.True(t, ok)

		originalExecutor, err := original.GetCommandExecutor()
		require.NoError(t, err)

		copiedExecutor, err := copied.GetCommandExecutor()
		require.NoError(t, err)

		require.NotNil(t, copiedExecutor)
		require.NotSame(t, originalExecutor, copiedExecutor)
	})

	t.Run("containers of the copy belong to the copy", func(t *testing.T) {
		original := getCommandExecutorDockerForDeepCopyTest(t)

		copied, ok := original.GetDeepCopy().(*commandexecutordocker.CommandExecutorDocker)
		require.True(t, ok)

		container, err := copied.GetContainerByName("deepcopy-testcontainer")
		require.NoError(t, err)

		commandExecutorContainer, ok := container.(*commandexecutordocker.CommandExecutorDockerContainer)
		require.True(t, ok)

		docker, err := commandExecutorContainer.GetDocker()
		require.NoError(t, err)
		require.Same(t, copied, docker)
		require.NotSame(t, original, docker)
	})

	t.Run("copy is usable", func(t *testing.T) {
		ctx := getCtx()

		original := getCommandExecutorDockerForDeepCopyTest(t)

		copied, ok := original.GetDeepCopy().(*commandexecutordocker.CommandExecutorDocker)
		require.True(t, ok)

		stdout, err := copied.RunCommandAndGetStdoutAsString(ctx, &parameteroptions.RunCommandOptions{
			Command: []string{"echo", "hello"},
		})
		require.NoError(t, err)
		require.EqualValues(t, "hello", strings.TrimSpace(stdout))

		// The original still works after it was copied.
		stdout, err = original.RunCommandAndGetStdoutAsString(ctx, &parameteroptions.RunCommandOptions{
			Command: []string{"echo", "world"},
		})
		require.NoError(t, err)
		require.EqualValues(t, "world", strings.TrimSpace(stdout))
	})

	t.Run("copy has the same host description", func(t *testing.T) {
		original := getCommandExecutorDockerForDeepCopyTest(t)

		copied, ok := original.GetDeepCopy().(*commandexecutordocker.CommandExecutorDocker)
		require.True(t, ok)

		originalDescription, err := original.GetHostDescription()
		require.NoError(t, err)

		copiedDescription, err := copied.GetHostDescription()
		require.NoError(t, err)

		require.EqualValues(t, originalDescription, copiedDescription)
	})

	t.Run("copy of an instance without command executor", func(t *testing.T) {
		original := new(commandexecutordocker.CommandExecutorDocker)

		copied, ok := original.GetDeepCopy().(*commandexecutordocker.CommandExecutorDocker)
		require.True(t, ok)
		require.NotSame(t, original, copied)

		_, err := copied.GetCommandExecutor()
		require.Error(t, err)
	})
}
