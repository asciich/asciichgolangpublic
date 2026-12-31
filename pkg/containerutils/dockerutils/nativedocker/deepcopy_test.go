package nativedocker_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/nativedocker"
)

func Test_Docker_GetDeepCopy(t *testing.T) {
	// Docker has no fields, so pointers to different instances may be identical.
	// Therefore only the type and the behavior of the copy are validated.

	t.Run("copy is a native Docker", func(t *testing.T) {
		docker := nativedocker.NewDocker()

		copied := docker.GetDeepCopy()
		require.NotNil(t, copied)

		_, ok := copied.(*nativedocker.Docker)
		require.True(t, ok)
	})

	t.Run("copy has the same host description", func(t *testing.T) {
		docker := nativedocker.NewDocker()

		originalDescription, err := docker.GetHostDescription()
		require.NoError(t, err)

		copiedDescription, err := docker.GetDeepCopy().GetHostDescription()
		require.NoError(t, err)

		require.EqualValues(t, originalDescription, copiedDescription)
	})

	t.Run("copy is usable", func(t *testing.T) {
		copied := nativedocker.NewDocker().GetDeepCopy()

		container, err := copied.GetContainerByName("deepcopy-testcontainer")
		require.NoError(t, err)

		name, err := container.GetName()
		require.NoError(t, err)
		require.EqualValues(t, "deepcopy-testcontainer", name)
	})
}
