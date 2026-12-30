package gitparameteroptions

import (
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// CloneOptions are the options used to clone a git repository.
type CloneOptions struct {
	// The URL or local path of the repository to clone.
	// E.g. "https://github.com/asciich/asciichgolangpublic.git"
	Url string

	// The directory the repository is cloned into.
	// The directory is created if it does not exist.
	OutputDir string
}

func NewCloneOptions() (c *CloneOptions) {
	return new(CloneOptions)
}

func (c *CloneOptions) GetUrl() (url string, err error) {
	if c.Url == "" {
		return "", tracederrors.TracedErrorf("Url not set")
	}

	return c.Url, nil
}

func (c *CloneOptions) GetOutputDir() (outputDir string, err error) {
	if c.OutputDir == "" {
		return "", tracederrors.TracedErrorf("OutputDir not set")
	}

	return c.OutputDir, nil
}
