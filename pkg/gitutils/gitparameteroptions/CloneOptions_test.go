package gitparameteroptions_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitparameteroptions"
)

func TestCloneOptions_GetUrl(t *testing.T) {
	t.Run("unset url returns error", func(t *testing.T) {
		url, err := gitparameteroptions.NewCloneOptions().GetUrl()
		require.Error(t, err)
		require.EqualValues(t, "", url)
	})

	t.Run("returns set url", func(t *testing.T) {
		options := &gitparameteroptions.CloneOptions{Url: "https://example.com/repo.git"}

		url, err := options.GetUrl()
		require.NoError(t, err)
		require.EqualValues(t, "https://example.com/repo.git", url)
	})
}

func TestCloneOptions_GetOutputDir(t *testing.T) {
	t.Run("unset output dir returns error", func(t *testing.T) {
		outputDir, err := gitparameteroptions.NewCloneOptions().GetOutputDir()
		require.Error(t, err)
		require.EqualValues(t, "", outputDir)
	})

	t.Run("returns set output dir", func(t *testing.T) {
		options := &gitparameteroptions.CloneOptions{OutputDir: "/tmp/repo"}

		outputDir, err := options.GetOutputDir()
		require.NoError(t, err)
		require.EqualValues(t, "/tmp/repo", outputDir)
	})
}
