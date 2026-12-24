package testcase

import (
	"context"
	"fmt"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testresults"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testutilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Maximum number of bytes of stdout and stderr added to a failed message.
const maxBashOutputBytesInMessage = 500

type TestCaseExecutorBash struct {
	TestCaseExecutorBase
}

func (t *TestCaseExecutorBash) GetName() (string, error) {
	return "bash", nil
}

func truncateBashOutputForMessage(output string) string {
	if len(output) <= maxBashOutputBytesInMessage {
		return output
	}

	return output[:maxBashOutputBytesInMessage] + "..."
}

func (t *TestCaseExecutorBash) Run(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor) (testutilsinterfaces.TestResult, error) {
	tStart := time.Now()

	name, err := t.GetTestCaseName()
	if err != nil {
		return nil, err
	}

	result := &testresults.TestCaseResult{
		Name: name,
	}

	if commandExecutor == nil {
		return nil, tracederrors.TracedErrorNil("commandExecutor")
	}

	script, err := t.GetBashScript()
	if err != nil {
		return nil, err
	}

	isLocalhost, err := commandExecutor.IsRunningOnLocalhost()
	if err != nil {
		return nil, err
	}

	// On localhost the bash command executor is used.
	// Otherwise the command executor of the test suite (e.g. SSH jumphost) has to start bash explicitly.
	var runner commandexecutorinterfaces.CommandExecutor
	var command []string
	if isLocalhost {
		runner = commandexecutorbashoo.Bash()
		command = []string{script}
	} else {
		runner = commandExecutor
		command = []string{"bash", "-c", script}
	}

	output, err := runner.RunCommand(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command:           command,
			AllowAllExitCodes: true,
		},
	)
	if err != nil {
		return nil, err
	}

	exitCode, err := output.GetReturnCode()
	if err != nil {
		return nil, err
	}

	tEnd := time.Now()

	if output.IsExitSuccess() {
		err = result.SetSuccessMessage("The bash test exited successfully.")
		if err != nil {
			return nil, err
		}
	} else {
		stdout, err := output.GetStdoutAsString()
		if err != nil {
			return nil, err
		}

		stderr, err := output.GetStderrAsString()
		if err != nil {
			return nil, err
		}

		baseMessage := fmt.Sprintf("The bash test failed and exited with code %d.", exitCode)
		if stdout != "" {
			baseMessage += "\nStdout: " + truncateBashOutputForMessage(stdout)
		}
		if stderr != "" {
			baseMessage += "\nStderr: " + truncateBashOutputForMessage(stderr)
		}

		failedMessage, err := t.FormatFailedMessage(baseMessage)
		if err != nil {
			return nil, err
		}

		err = result.SetFailedMessage(failedMessage)
		if err != nil {
			return nil, err
		}
	}

	err = result.SetTimeStart(&tStart)
	if err != nil {
		return nil, err
	}

	err = result.SetTimeEnd(&tEnd)
	if err != nil {
		return nil, err
	}

	return result, nil
}
