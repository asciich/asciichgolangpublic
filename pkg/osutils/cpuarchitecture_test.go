package osutils_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils"
)

func Test_GetCPUArchitecture(t *testing.T) {
	t.Run("returns a supported architecture", func(t *testing.T) {
		arch, err := osutils.GetCPUArchitecture(contextutils.ContextVerbose())
		require.NoError(t, err)
		require.Contains(t, []string{"amd64", "arm64"}, arch)
	})

	t.Run("matches the architecture of the Go runtime", func(t *testing.T) {
		arch, err := osutils.GetCPUArchitecture(contextutils.ContextVerbose())
		require.NoError(t, err)
		require.EqualValues(t, runtime.GOARCH, arch)
	})

	t.Run("is idempotent", func(t *testing.T) {
		ctx := contextutils.ContextVerbose()

		first, err := osutils.GetCPUArchitecture(ctx)
		require.NoError(t, err)

		second, err := osutils.GetCPUArchitecture(ctx)
		require.NoError(t, err)

		require.EqualValues(t, first, second)
	})
}
