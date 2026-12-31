package gitutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/nativegit"
)

// Clone clones a repository with the given options on the local machine.
//
// A repository (e.g. hosted on github) is cloned by setting options.Url
// and the directory to clone into is set by options.OutputDir.
func Clone(ctx context.Context, options *gitparameteroptions.CloneOptions) (gitinterfaces.GitRepository, error) {
	return nativegit.Clone(ctx, options)
}
