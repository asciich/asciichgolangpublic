package commandexecutorgit

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/commandexecutorgitoo"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Clone clones the repository given by options.Url into options.OutputDir using the git binary
// available on the host of the given commandExecutor.
//
// The function is idempotent: If options.OutputDir already contains a git repository nothing is cloned.
//
// The source (options.Url) is intentionally not logged since it can contain credentials.
func Clone(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, options *gitparameteroptions.CloneOptions) (gitinterfaces.GitRepository, error) {
	if commandExecutor == nil {
		return nil, tracederrors.TracedErrorNil("commandExecutor")
	}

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

	hostDescription, err := commandExecutor.GetHostDescription()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Clone git repository to '%s' on host '%s' started.", outputDir, hostDescription)

	repo, err := commandexecutorgitoo.New(commandExecutor, outputDir)
	if err != nil {
		return nil, err
	}

	isInitialized, err := repo.IsInitialized(ctx)
	if err != nil {
		return nil, err
	}

	if isInitialized {
		logging.LogInfoByCtxf(ctx, "'%s' is already a git repository on host '%s'. Skip clone.", outputDir, hostDescription)
	} else {
		// The "--" ends the option parsing so a url starting with "-" can not be interpreted as option.
		_, err = commandExecutor.RunCommand(
			commandexecutorgeneric.WithLiveOutputOnStdoutIfVerbose(ctx),
			&parameteroptions.RunCommandOptions{
				Command: []string{"git", "clone", "--", url, outputDir},
			},
		)
		if err != nil {
			return nil, err
		}

		logging.LogChangedByCtxf(ctx, "Cloned git repository to '%s' on host '%s'.", outputDir, hostDescription)
	}

	logging.LogInfoByCtxf(ctx, "Clone git repository to '%s' on host '%s' finished.", outputDir, hostDescription)

	return repo, nil
}
