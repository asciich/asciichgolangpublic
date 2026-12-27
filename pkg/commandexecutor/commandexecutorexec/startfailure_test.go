package commandexecutorexec_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexec"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

const nonExistingCommand = "asciichgolangpublic-no-such-command"

// requireStartFailureError validates the error returned for a command which could not be started.
//
// The error must name the command and must not be the misleading follow-up error caused by
// using a pipe which was already closed by a failed start of the process.
func requireStartFailureError(t *testing.T, err error, command string) {
	t.Helper()

	require.Error(t, err)
	require.NotContains(t, err.Error(), "file already closed")
	require.Contains(t, err.Error(), command)
}

type startFailureTestCase struct {
	name    string
	command string
}

// getStartFailureTestCases returns commands for which the start of the process always fails.
func getStartFailureTestCases(t *testing.T) []startFailureTestCase {
	t.Helper()

	// A file without any executable bit can not be started.
	notExecutable := filepath.Join(t.TempDir(), "not-executable.sh")
	require.NoError(t, os.WriteFile(notExecutable, []byte("#!/bin/sh\necho hello\n"), 0o600))

	return []startFailureTestCase{
		{name: "command not found", command: nonExistingCommand},
		{name: "file is not executable", command: notExecutable},
	}
}

// Test_StartFailure validates that a failing start of the process is reported with the real reason.
//
// Regression test: The error of cmd.Start() was ignored in RunCommand. The code then read from the
// already closed stdout pipe and returned the misleading error:
//
//	Error reading command output: read |0: file already closed
func Test_StartFailure(t *testing.T) {
	for _, tc := range getStartFailureTestCases(t) {
		t.Run("RunCommand_"+tc.name, func(t *testing.T) {
			_, err := commandexecutorexec.RunCommand(
				getCtx(),
				&parameteroptions.RunCommandOptions{
					Command: []string{tc.command, "--list", "some-file"},
				},
			)

			requireStartFailureError(t, err, tc.command)
		})

		t.Run("RunCommand_with_stdin_"+tc.name, func(t *testing.T) {
			_, err := commandexecutorexec.RunCommand(
				getCtx(),
				&parameteroptions.RunCommandOptions{
					Command:     []string{tc.command},
					StdinString: "some input",
				},
			)

			requireStartFailureError(t, err, tc.command)
		})

		// In RunCommandAndGetStdoutAsIoReadCloser the error handling of a failed start closed the
		// already closed stdout pipe. The resulting 'file already closed' error replaced the real error.
		t.Run("RunCommandAndGetStdoutAsIoReadCloser_"+tc.name, func(t *testing.T) {
			readCloser, err := commandexecutorexec.RunCommandAndGetStdoutAsIoReadCloser(
				getCtx(),
				&parameteroptions.RunCommandOptions{
					Command: []string{tc.command},
				},
			)
			if readCloser != nil {
				defer readCloser.Close()
			}

			requireStartFailureError(t, err, tc.command)
		})

		// Same as above for the stdin pipe of RunCommandAndGetStdinAsIoWriteCloser.
		t.Run("RunCommandAndGetStdinAsIoWriteCloser_"+tc.name, func(t *testing.T) {
			writeCloser, err := commandexecutorexec.RunCommandAndGetStdinAsIoWriteCloser(
				getCtx(),
				&parameteroptions.RunCommandOptions{
					Command: []string{tc.command},
				},
			)
			if writeCloser != nil {
				defer writeCloser.Close()
			}

			requireStartFailureError(t, err, tc.command)
		})
	}
}
