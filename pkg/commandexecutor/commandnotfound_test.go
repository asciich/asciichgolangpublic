package commandexecutor_test

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

const nonExistingCommand = "asciichgolangpublic-no-such-command"

// requireCommandNotFoundError validates the error returned for a command which does not exist.
//
// The error must name the command and must not be the misleading follow-up error caused by
// using a pipe which was already closed by a failed start of the process.
func requireCommandNotFoundError(t *testing.T, err error) {
	t.Helper()

	require.Error(t, err)
	require.NotContains(t, err.Error(), "file already closed")
	require.Contains(t, err.Error(), nonExistingCommand)
}

// Test_CommandNotFound validates that all implementations report a not existing command in a comparable way.
//
// Regression test: The Exec implementation ignored the error of the process start and returned
//
//	Error reading command output: read |0: file already closed
//
// instead of the real reason. The Bash implementation reports the exit code 127 of bash and
// is the reference for the expected behavior.
func Test_CommandNotFound(t *testing.T) {
	for _, implementationName := range []string{"Bash", "Exec"} {
		commandExecutor := getCommandExecutorByImplementationName(implementationName)

		t.Run(implementationName+"_RunCommand", func(t *testing.T) {
			_, err := commandExecutor.RunCommand(
				contextutils.ContextVerbose(),
				&parameteroptions.RunCommandOptions{
					Command: []string{nonExistingCommand, "--list", "some-file"},
				},
			)

			requireCommandNotFoundError(t, err)
		})

		t.Run(implementationName+"_RunCommandAndGetStdoutAsString", func(t *testing.T) {
			stdout, err := commandExecutor.RunCommandAndGetStdoutAsString(
				contextutils.ContextVerbose(),
				&parameteroptions.RunCommandOptions{
					Command: []string{nonExistingCommand, "--list", "some-file"},
				},
			)

			requireCommandNotFoundError(t, err)
			require.Empty(t, stdout)
		})

		t.Run(implementationName+"_RunCommandAndGetStdoutAsIoReadCloser", func(t *testing.T) {
			readCloser, err := commandExecutor.RunCommandAndGetStdoutAsIoReadCloser(
				contextutils.ContextVerbose(),
				&parameteroptions.RunCommandOptions{
					Command: []string{nonExistingCommand},
				},
			)
			if err == nil {
				// Implementations which start the process lazily report the error while reading.
				defer readCloser.Close()

				_, err = io.ReadAll(readCloser)
			}

			requireCommandNotFoundError(t, err)
		})
	}
}
