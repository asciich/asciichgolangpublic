package nativegit

import (
	"context"
	"errors"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/transport"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/nativegitoo"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Clone clones the repository given by options.Url into options.OutputDir using native golang.
//
// The function is idempotent: If options.OutputDir already contains a git repository nothing is cloned.
//
// The source (options.Url) is intentionally not logged since it can contain credentials.
func Clone(ctx context.Context, options *gitparameteroptions.CloneOptions) (gitinterfaces.GitRepository, error) {
	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	url, err := options.GetUrl()
	if err != nil {
		return nil, err
	}

	outputDir, err := options.GetOutputDir()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Clone git repository to '%s' started.", outputDir)

	_, err = git.PlainOpen(outputDir)
	if err == nil {
		logging.LogInfoByCtxf(ctx, "'%s' is already a git repository. Skip clone.", outputDir)
	} else if errors.Is(err, git.ErrRepositoryNotExists) {
		err = cloneToDirectory(ctx, url, outputDir)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, tracederrors.TracedErrorf("Check if '%s' is already a git repository failed: %w", outputDir, err)
	}

	ret, err := nativegitoo.NewGitRepositoryFromPath(outputDir)
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Clone git repository to '%s' finished.", outputDir)

	return ret, nil
}

func cloneToDirectory(ctx context.Context, url string, outputDir string) error {
	_, err := git.PlainCloneContext(ctx, outputDir, false, &git.CloneOptions{
		URL: url,
	})
	if err == nil {
		logging.LogChangedByCtxf(ctx, "Cloned git repository to '%s'.", outputDir)
		return nil
	}

	if !errors.Is(err, transport.ErrEmptyRemoteRepository) {
		return tracederrors.TracedErrorf("Clone git repository to '%s' failed: %w", outputDir, err)
	}

	logging.LogInfoByCtxf(ctx, "The repository to clone into '%s' is empty. Initialize a new repository and add the remote.", outputDir)

	repo, err := git.PlainInit(outputDir, false)
	if err != nil {
		return tracederrors.TracedErrorf("Initialize git repository '%s' after cloning an empty repository failed: %w", outputDir, err)
	}

	_, err = repo.CreateRemote(&config.RemoteConfig{
		Name: "origin",
		URLs: []string{url},
	})
	if err != nil {
		return tracederrors.TracedErrorf("Add remote 'origin' to git repository '%s' failed: %w", outputDir, err)
	}

	logging.LogChangedByCtxf(ctx, "Initialized git repository '%s' with remote 'origin' since the cloned repository is empty.", outputDir)

	return nil
}
