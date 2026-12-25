package containeroptions_test

import (
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/containeroptions"
)

func Test_DownloadImageOptions_GetArchitectureOrDefault(t *testing.T) {
	t.Run("nil options use the host architecture", func(t *testing.T) {
		var options *containeroptions.DownloadImageOptions
		require.EqualValues(t, runtime.GOARCH, options.GetArchitectureOrDefault())
	})

	t.Run("unset architecture uses the host architecture", func(t *testing.T) {
		options := &containeroptions.DownloadImageOptions{}
		require.EqualValues(t, runtime.GOARCH, options.GetArchitectureOrDefault())
	})

	t.Run("whitespace only architecture uses the host architecture", func(t *testing.T) {
		options := &containeroptions.DownloadImageOptions{Architecture: "  "}
		require.EqualValues(t, runtime.GOARCH, options.GetArchitectureOrDefault())
	})

	t.Run("explicit architecture is used", func(t *testing.T) {
		options := &containeroptions.DownloadImageOptions{Architecture: "arm64"}
		require.EqualValues(t, "arm64", options.GetArchitectureOrDefault())
	})
}
