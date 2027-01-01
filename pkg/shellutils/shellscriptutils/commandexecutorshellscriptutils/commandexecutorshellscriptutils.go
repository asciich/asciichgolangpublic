package commandexecutorshellscriptutils

import (
	"context"
	"encoding/base64"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/genericshellscriptutils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Prints 'yes' followed by the base64 encoded content, 'no' if the file is not readable or 'error' if the encoding failed.
//
// $1 is the path of the script.
const readScriptCommand = `if [ -f "$1" ] && [ -r "$1" ]; then if b=$(base64 < "$1"); then printf 'yes\n'; printf '%s' "$b" | tr -d '\n'; else printf 'error\n'; fi; else printf 'no\n'; fi`

// Writes the base64 encoded content to a temporary file first. The script is only overwritten if decoding worked.
// Prints 'done' on success, 'failed' if the decoding or writing failed and 'no' if the script is not a writable file.
//
// $1 is the base64 encoded new content, $2 is the path of the script.
const writeScriptCommand = `if [ -f "$2" ] && [ -w "$2" ]; then tmp=$(mktemp) || exit 1; if printf '%s' "$1" | base64 -d > "$tmp" && cat "$tmp" > "$2"; then printf 'done\n'; else printf 'failed\n'; fi; rm -f "$tmp"; else printf 'no\n'; fi`

func readScriptContent(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, scriptPath string) (string, error) {
	stdout, err := commandExecutor.RunCommandAndGetStdoutAsString(
		ctx,
		&parameteroptions.RunCommandOptions{
			Command: []string{"sh", "-c", readScriptCommand, "sh", scriptPath},
		},
	)
	if err != nil {
		return "", err
	}

	status, encoded, _ := strings.Cut(strings.TrimSpace(stdout), "\n")

	switch status {
	case "yes":
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
		if err != nil {
			return "", tracederrors.TracedErrorf("Unable to decode the content of shell script '%s': %w", scriptPath, err)
		}

		return string(decoded), nil
	case "no":
		return "", tracederrors.TracedErrorf("Shell script '%s' is not a readable file.", scriptPath)
	default:
		return "", tracederrors.TracedErrorf("Unable to read shell script '%s'. Unexpected status '%s'.", scriptPath, status)
	}
}

// Reads the global variable varName of the shell script scriptPath using the commandExecutor.
//
// Variables inside functions are ignored. If the variable is defined multiple times the last value is returned.
// If the variable is not defined an error wrapping ErrVariableNotFound is returned.
//
// No root privileges are required.
func ReadVariableAsString(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, scriptPath string, varName string) (string, error) {
	if commandExecutor == nil {
		return "", tracederrors.TracedErrorNil("commandExecutor")
	}

	if scriptPath == "" {
		return "", tracederrors.TracedErrorEmptyString("scriptPath")
	}

	if varName == "" {
		return "", tracederrors.TracedErrorEmptyString("varName")
	}

	logging.LogInfoByCtxf(ctx, "Read variable '%s' of shell script '%s' using command executor started.", varName, scriptPath)

	content, err := readScriptContent(ctx, commandExecutor, scriptPath)
	if err != nil {
		return "", err
	}

	ret, err := genericshellscriptutils.ReadVariableAsString(content, varName)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to read variable '%s' of shell script '%s': %w", varName, scriptPath, err)
	}

	logging.LogInfoByCtxf(ctx, "Read variable '%s' of shell script '%s' using command executor finished.", varName, scriptPath)

	return ret, nil
}

// Sets the global string variable varName of the shell script scriptPath using the commandExecutor.
//
// If the variable does not exist it is added to the global variable declaration on top of the script.
// If the variable is defined multiple times the last definition is overwritten.
// If the variable already has the requested value the script is not changed.
//
// No root privileges are required.
func WriteStringVariable(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, scriptPath string, varName string, value string) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	if scriptPath == "" {
		return tracederrors.TracedErrorEmptyString("scriptPath")
	}

	if varName == "" {
		return tracederrors.TracedErrorEmptyString("varName")
	}

	logging.LogInfoByCtxf(ctx, "Write variable '%s' to shell script '%s' using command executor started.", varName, scriptPath)

	content, err := readScriptContent(ctx, commandExecutor, scriptPath)
	if err != nil {
		return err
	}

	newContent, changed, err := genericshellscriptutils.WriteStringVariable(content, varName, value)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to set variable '%s' in shell script '%s': %w", varName, scriptPath, err)
	}

	if !changed {
		logging.LogInfoByCtxf(ctx, "Variable '%s' in shell script '%s' already has the requested value.", varName, scriptPath)
	} else {
		encoded := base64.StdEncoding.EncodeToString([]byte(newContent))

		stdout, err := commandExecutor.RunCommandAndGetStdoutAsString(
			ctx,
			&parameteroptions.RunCommandOptions{
				Command: []string{"sh", "-c", writeScriptCommand, "sh", encoded, scriptPath},
			},
		)
		if err != nil {
			return err
		}

		status := strings.TrimSpace(stdout)
		switch status {
		case "done":
		case "no":
			return tracederrors.TracedErrorf("Shell script '%s' is not a writable file.", scriptPath)
		default:
			return tracederrors.TracedErrorf("Unable to write shell script '%s'. Unexpected status '%s'.", scriptPath, status)
		}

		logging.LogChangedByCtxf(ctx, "Variable '%s' in shell script '%s' set.", varName, scriptPath)
	}

	logging.LogInfoByCtxf(ctx, "Write variable '%s' to shell script '%s' using command executor finished.", varName, scriptPath)

	return nil
}
