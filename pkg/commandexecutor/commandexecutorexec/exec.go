package commandexecutorexec

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandoutput"
	"github.com/asciich/asciichgolangpublic/pkg/environmentvariables"
	"github.com/asciich/asciichgolangpublic/pkg/ioutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/windowsutils"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shelllinehandler"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

func RunCommandAndGetStdoutAsBytes(ctx context.Context, options *parameteroptions.RunCommandOptions) ([]byte, error) {
	output, err := RunCommand(ctx, options)
	if err != nil {
		return nil, err
	}

	stdout, err := output.GetStdoutAsBytes()
	if err != nil {
		return nil, err
	}

	return stdout, nil
}

func RunCommandAndGetStdoutAsString(ctx context.Context, options *parameteroptions.RunCommandOptions) (string, error) {
	output, err := RunCommand(ctx, options)
	if err != nil {
		return "", err
	}

	stdout, err := output.GetStdoutAsString()
	if err != nil {
		return "", err
	}

	return stdout, nil
}

func RunCommand(ctx context.Context, options *parameteroptions.RunCommandOptions) (*commandoutput.CommandOutput, error) {
	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	command, err := options.GetFullCommand()
	if err != nil {
		return nil, err
	}

	commandJoined, err := options.GetJoinedFullCommand()
	if err != nil {
		return nil, err
	}

	hostDescription := "localhost"

	logging.LogInfoByCtxf(ctx, "Exec command '%s' on '%s' started.", commandJoined, hostDescription)

	const avoidExecEnvVarName = "ASCIICHGOLANGPUBLIC_AVOID_EXEC"
	const trueValue = "1"
	if os.Getenv(avoidExecEnvVarName) == trueValue {
		return nil, tracederrors.TracedErrorf(
			"env var '%s' is set to '%s'. The command exec is therefore blocked. The blocked command is '%s'",
			avoidExecEnvVarName,
			trueValue,
			commandJoined,
		)
	}

	// Use CommandContext so the process is killed when the context is cancelled
	// or its deadline is exceeded. This closes the pipes and unblocks the
	// stdout scanner below.
	cmd := exec.CommandContext(ctx, command[0])
	if len(command) > 1 {
		cmd = exec.CommandContext(ctx, command[0], command[1:]...)
	}

	var stderr bytes.Buffer

	stdoutPipe, err := cmd.StdoutPipe()
	if err != nil {
		return nil, tracederrors.TracedError(err)
	}
	cmd.Stderr = &stderr

	commandOutput := new(commandoutput.CommandOutput)

	if len(options.AdditionalEnvVars) > 0 {
		envVars, err := environmentvariables.SetEnvVarsInStringSlice(os.Environ(), options.AdditionalEnvVars)
		if err != nil {
			return nil, err
		}

		cmd.Env = envVars
	}

	writeStdin := options.IsStdinStringSet()

	var stdin io.WriteCloser

	if writeStdin {
		stdin, err = cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		defer stdin.Close()
	}

	// A failing start (e.g. executable not found or not executable) closes the pipes created above.
	// The error must be returned right away. Otherwise the closed pipes are used below and the
	// real reason is hidden behind a misleading 'file already closed' error.
	err = cmd.Start()
	if err != nil {
		return nil, tracederrors.TracedErrorf(
			"Unable to start command '%s' on '%s': %w",
			commandJoined,
			hostDescription,
			err,
		)
	}

	if writeStdin {
		bytesToWrite := []byte(options.StdinString)
		nBytesToWrite := len(bytesToWrite)

		nWrittenBytes, err := stdin.Write([]byte(options.StdinString))
		if err != nil {
			return nil, err
		}

		if nBytesToWrite != nWrittenBytes {
			return nil, tracederrors.TracedErrorf(
				"Writing to stdin of command '%v' failed. Expected '%d' bytes to write but '%d' got written",
				command,
				nBytesToWrite,
				nWrittenBytes,
			)
		}

		stdin.Close()
	}

	scanner := bufio.NewScanner(stdoutPipe)

	scanner.Split(bufio.ScanBytes)
	stdoutBytes := []byte{}
	goOn := true
	lastProcessedByteWasNewLine := false
	for {
		lastProcessedByteWasNewLine = false
		line := ""
		for {
			goOn = scanner.Scan()
			if !goOn {
				break
			}

			b := scanner.Text()
			if b == "\n" {
				lastProcessedByteWasNewLine = true
				break
			} else {
				lastProcessedByteWasNewLine = false
			}

			line += b
		}

		if goOn {
			if commandexecutorgeneric.IsLiveOutputOnStdoutEnabled(ctx) {
				mOutput := line

				if windowsutils.IsRunningOnWindows() {
					if len(mOutput) > 0 {
						if []byte(mOutput)[0] == 0x00 {
							mOutput = string([]byte(mOutput)[1:])
						}
					}

					mOutput, err = windowsutils.DecodeStringAsString(mOutput)
					if err != nil {
						return nil, err
					}
				}

				fmt.Println(mOutput)
			}
		}

		stdoutBytes = append(stdoutBytes, []byte(line)...)
		if lastProcessedByteWasNewLine {
			stdoutBytes = append(stdoutBytes, byte('\n'))
		}

		if !goOn {
			break
		}
	}

	// Check for scanner errors after the loop completes
	if err := scanner.Err(); err != nil {
		return nil, tracederrors.TracedErrorf("Error reading command output: %w", err)
	}

	err = cmd.Wait()
	if err != nil {
		// If the context was cancelled or its deadline exceeded, the process was
		// killed by CommandContext. Surface the context error so callers can
		// react to it (e.g. timeouts in IsReachable).
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, tracederrors.TracedErrorf(
				"Command '%s' on '%s' aborted by context: %w",
				commandJoined,
				hostDescription,
				ctxErr,
			)
		}
		commandOutput.SetCmdRunError(err)
	}

	err = commandOutput.SetStdout(stdoutBytes)
	if err != nil {
		return nil, err
	}

	stderrBytes := stderr.Bytes()
	if windowsutils.IsRunningOnWindows() {
		stderrBytes, err = windowsutils.DecodeAsBytes(stderrBytes)
		if err != nil {
			return nil, err
		}
	}

	err = commandOutput.SetStderr(stderrBytes)
	if err != nil {
		return nil, err
	}

	if cmd.ProcessState == nil {
		return nil, tracederrors.TracedErrorf(
			"unable to get exit code for failed command: '%v': '%v'",
			commandJoined,
			commandOutput.GetCmdRunErrorStringOrEmptyStringIfUnset(),
		)
	}

	err = commandOutput.SetReturnCode(cmd.ProcessState.ExitCode())
	if err != nil {
		return nil, err
	}

	returnCode, err := commandOutput.GetReturnCode()
	if err != nil {
		return nil, err
	}

	if !commandOutput.IsExitSuccess() {
		if options.AllowAllExitCodes {
			logging.LogInfoByCtxf(
				ctx,
				"Command '%v' has exit code '%d' != 0 but all exit codes are allowed by runOptions.AllowAllExitCodes.",
				commandJoined,
				returnCode,
			)
		} else {
			errorMessage := fmt.Sprintf(
				"Command failed: '%v', %v\n%v",
				commandJoined,
				commandOutput.GetCmdRunErrorStringOrEmptyStringIfUnset(),
				commandOutput.GetStderrAsStringOrEmptyIfUnset(),
			)
			return commandOutput, tracederrors.TracedError(errorMessage)
		}
	}

	logging.LogInfoByCtxf(ctx, "Exec command '%s' on '%s' finished.", commandJoined, hostDescription)

	return commandOutput, nil
}

func RunCommandAndGetStdoutAsIoReadCloser(ctx context.Context, options *parameteroptions.RunCommandOptions) (io.ReadCloser, error) {
	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	fullCommand, err := options.GetFullCommand()
	if err != nil {
		return nil, err
	}

	fullCommandJoined, err := options.GetJoinedFullCommand()
	if err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, fullCommand[0])
	if len(fullCommand) > 0 {
		cmd = exec.CommandContext(ctx, fullCommand[0], fullCommand[1:]...)
	}

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create stdout pipe: %w", err)
	}

	err = cmd.Start()
	if err != nil {
		// A failing start already closes the stdout pipe.
		// Closing it again would fail with 'file already closed' and hide the real error.
		return nil, tracederrors.TracedErrorf("Failed to start command '%s': %w", fullCommandJoined, err)
	}

	var waitOnce sync.Once
	var cmdErr error

	waitForCmd := func() error {
		waitOnce.Do(func() {
			cmdErr = cmd.Wait()
		})
		return cmdErr
	}

	ret := &ioutils.ReadCloser{
		CloseFunc: func() error {
			// Ensure Wait is called on close (if not already via EOF).
			waitForCmd()
			return nil
		},
		ReadFunc: func(p []byte) (n int, err error) {
			n, err = stdout.Read(p)
			if err == io.EOF {
				// All reads are done, NOW it's safe to call Wait.
				cmdErr := waitForCmd()
				if cmdErr != nil {
					return n, tracederrors.TracedErrorf(
						"Command '%s' failed: %w", fullCommandJoined, cmdErr,
					)
				}
				return n, io.EOF
			}
			return n, err
		},
	}

	return ret, nil
}

func RunCommandAndGetStdinAsIoWriteCloser(ctx context.Context, options *parameteroptions.RunCommandOptions) (io.WriteCloser, error) {
	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	fullCommand, err := options.GetFullCommand()
	if err != nil {
		return nil, err
	}

	fullCommandJoined, err := shelllinehandler.Join(fullCommand)
	if err != nil {
		return nil, err
	}

	cmd := exec.CommandContext(ctx, fullCommand[0])
	if len(fullCommand) > 0 {
		cmd = exec.CommandContext(ctx, fullCommand[0], fullCommand[1:]...)
	}

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create stdin pipe: %w", err)
	}

	err = cmd.Start()
	if err != nil {
		// A failing start already closes the stdin pipe.
		// Closing it again would fail with 'file already closed' and hide the real error.
		return nil, tracederrors.TracedErrorf("Failed to start command '%s': %w", fullCommandJoined, err)
	}

	// Wait for the command in a goroutine and capture the exit error.
	waitDone := make(chan struct{})
	var cmdErr error
	var cmdErrMux sync.Mutex
	go func() {
		cmdErrMux.Lock()
		cmdErr = cmd.Wait()
		cmdErrMux.Unlock()
		close(waitDone)
	}()

	ret := &ioutils.WriteCloser{
		CloseFunc: func() error {
			err := stdin.Close()
			if err != nil {
				return tracederrors.TracedErrorf("Failed to close stdin: %w", err)
			}

			select {
			case <-time.After(10 * time.Second):
				err := cmd.Process.Kill()
				if err != nil {
					if !errors.Is(err, os.ErrProcessDone) {
						return tracederrors.TracedErrorf("Failed to kill command in WriteCloser: %w", err)
					}
				}
				logging.LogInfoByCtxf(ctx, "Killed WriteCloser process '%s'.", fullCommandJoined)
			case <-waitDone:
				cmdErrMux.Lock()
				currentCmdErr := cmdErr
				cmdErrMux.Unlock()
				if currentCmdErr != nil {
					logging.LogErrorByCtxf(ctx, "WriteCloser command '%s' finished with error: %v\n", fullCommandJoined, currentCmdErr)
					return tracederrors.TracedErrorf("Command '%s' failed: %w", fullCommandJoined, currentCmdErr)
				}
				logging.LogInfoByCtxf(ctx, "WriteCloser command '%s' finished successfully", fullCommandJoined)
			}

			return nil
		},
		WriteFunc: func(p []byte) (n int, err error) {
			// Check if the command has already exited with an error.
			select {
			case <-waitDone:
				cmdErrMux.Lock()
				currentCmdErr := cmdErr
				cmdErrMux.Unlock()
				if currentCmdErr != nil {
					return 0, tracederrors.TracedErrorf(
						"Command '%s' failed: %w", fullCommandJoined, currentCmdErr,
					)
				}
			default:
				// Command still running, proceed with write.
			}

			n, err = stdin.Write(p)
			if err != nil {
				// Write failed, check if command exited.
				select {
				case <-waitDone:
					cmdErrMux.Lock()
					currentCmdErr := cmdErr
					cmdErrMux.Unlock()
					if currentCmdErr != nil {
						return n, tracederrors.TracedErrorf(
							"Command '%s' failed: %w", fullCommandJoined, currentCmdErr,
						)
					}
				default:
				}
				return n, tracederrors.TracedErrorf("Failed to write to stdin: %w", err)
			}
			return n, nil
		},
	}

	return ret, nil
}
