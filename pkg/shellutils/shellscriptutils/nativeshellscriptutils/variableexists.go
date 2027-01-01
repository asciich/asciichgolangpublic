package nativeshellscriptutils

import (
	"context"
	"os"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/genericshellscriptutils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Returns true if the variable varName is defined in the global scope of the shell script scriptPath.
//
// Variables inside functions are ignored. A variable with an empty value exists.
// The script is not changed.
//
// No root privileges are required.
func VariableExists(ctx context.Context, scriptPath string, varName string) (bool, error) {
	if scriptPath == "" {
		return false, tracederrors.TracedErrorEmptyString("scriptPath")
	}

	if varName == "" {
		return false, tracederrors.TracedErrorEmptyString("varName")
	}

	logging.LogInfoByCtxf(ctx, "Check if variable '%s' exists in shell script '%s' started.", varName, scriptPath)

	content, err := os.ReadFile(scriptPath)
	if err != nil {
		return false, tracederrors.TracedErrorf("Unable to read shell script '%s': %w", scriptPath, err)
	}

	ret, err := genericshellscriptutils.VariableExists(string(content), varName)
	if err != nil {
		return false, tracederrors.TracedErrorf("Unable to check if variable '%s' exists in shell script '%s': %w", varName, scriptPath, err)
	}

	logging.LogInfoByCtxf(ctx, "Check if variable '%s' exists in shell script '%s' finished. Exists: '%v'.", varName, scriptPath, ret)

	return ret, nil
}
