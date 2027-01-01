package nativeshellscriptutils

import (
	"context"
	"os"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/genericshellscriptutils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Reads the global variable varName of the shell script scriptPath.
//
// Variables inside functions are ignored. If the variable is defined multiple times the last value is returned.
// If the variable is not defined an error wrapping ErrVariableNotFound is returned.
//
// No root privileges are required.
func ReadVariableAsString(ctx context.Context, scriptPath string, varName string) (string, error) {
	if scriptPath == "" {
		return "", tracederrors.TracedErrorEmptyString("scriptPath")
	}

	if varName == "" {
		return "", tracederrors.TracedErrorEmptyString("varName")
	}

	logging.LogInfoByCtxf(ctx, "Read variable '%s' of shell script '%s' started.", varName, scriptPath)

	content, err := os.ReadFile(scriptPath)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to read shell script '%s': %w", scriptPath, err)
	}

	ret, err := genericshellscriptutils.ReadVariableAsString(string(content), varName)
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to read variable '%s' of shell script '%s': %w", varName, scriptPath, err)
	}

	logging.LogInfoByCtxf(ctx, "Read variable '%s' of shell script '%s' finished.", varName, scriptPath)

	return ret, nil
}

// Sets the global string variable varName of the shell script scriptPath.
//
// If the variable does not exist it is added to the global variable declaration on top of the script.
// If the variable is defined multiple times the last definition is overwritten.
// If the variable already has the requested value the script is not changed.
//
// No root privileges are required.
func WriteStringVariable(ctx context.Context, scriptPath string, varName string, value string) error {
	if scriptPath == "" {
		return tracederrors.TracedErrorEmptyString("scriptPath")
	}

	if varName == "" {
		return tracederrors.TracedErrorEmptyString("varName")
	}

	logging.LogInfoByCtxf(ctx, "Write variable '%s' to shell script '%s' started.", varName, scriptPath)

	content, err := os.ReadFile(scriptPath)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to read shell script '%s': %w", scriptPath, err)
	}

	newContent, changed, err := genericshellscriptutils.WriteStringVariable(string(content), varName, value)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to set variable '%s' in shell script '%s': %w", varName, scriptPath, err)
	}

	if !changed {
		logging.LogInfoByCtxf(ctx, "Variable '%s' in shell script '%s' already has the requested value.", varName, scriptPath)
	} else {
		info, err := os.Stat(scriptPath)
		if err != nil {
			return tracederrors.TracedErrorf("Unable to stat shell script '%s': %w", scriptPath, err)
		}

		// The permissions are only used if the file is created. The existing file keeps its permissions.
		err = os.WriteFile(scriptPath, []byte(newContent), info.Mode().Perm())
		if err != nil {
			return tracederrors.TracedErrorf("Unable to write shell script '%s': %w", scriptPath, err)
		}

		logging.LogChangedByCtxf(ctx, "Variable '%s' in shell script '%s' set.", varName, scriptPath)
	}

	logging.LogInfoByCtxf(ctx, "Write variable '%s' to shell script '%s' finished.", varName, scriptPath)

	return nil
}
