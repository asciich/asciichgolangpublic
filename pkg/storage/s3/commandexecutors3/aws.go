package commandexecutors3

import (
	"context"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Prefix used by the shell scripts to report an unexpected error.
const outputPrefixError = "error:"

// Prefix used by the shell scripts to report a successful operation with a result.
const outputPrefixOk = "ok:"

// Runs the script using "sh -c" and returns the trimmed stdout.
//
// The args are available as "$1", "$2", ... in the script. This way no value is ever
// concatenated into the script itself.
//
// The scripts are written to always exit with 0 and to print a well defined result.
// This way a missing resource can be distinguished from a failed execution.
func runShellScript(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, script string, args ...string) (string, error) {
	if commandExecutor == nil {
		return "", tracederrors.TracedErrorNil("commandExecutor")
	}

	if script == "" {
		return "", tracederrors.TracedErrorEmptyString("script")
	}

	command := append([]string{"sh", "-c", script, "sh"}, args...)

	output, err := commandExecutor.RunCommand(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: command,
		},
	)
	if err != nil {
		return "", err
	}

	stdout, err := output.GetStdoutAsString()
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(stdout), nil
}

// Returns an error if the stdout reports an error.
func checkOutputForError(operation string, stdout string) error {
	if strings.HasPrefix(stdout, outputPrefixError) {
		return tracederrors.TracedErrorf("%s failed: %s", operation, strings.TrimSpace(strings.TrimPrefix(stdout, outputPrefixError)))
	}

	return nil
}

func unexpectedOutputError(operation string, stdout string) error {
	return tracederrors.TracedErrorf("%s returned the unexpected output '%s'.", operation, stdout)
}
