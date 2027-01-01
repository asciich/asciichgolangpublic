package shellscriptutils

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/genericshellscriptutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/nativeshellscriptutils"
)

// Returned (wrapped) if a variable is not defined in the global scope of the script.
var ErrVariableNotFound = genericshellscriptutils.ErrVariableNotFound

// Returned (wrapped) if the variable name is not a valid shell variable name.
var ErrInvalidVariableName = genericshellscriptutils.ErrInvalidVariableName

// Reads the global variable varName of the shell script scriptPath on the local machine.
//
// Variables inside functions are ignored. If the variable is defined multiple times the last value is returned.
// If the variable is not defined an error wrapping ErrVariableNotFound is returned.
//
// No root privileges are required.
func ReadVariableAsString(ctx context.Context, scriptPath string, varName string) (string, error) {
	return nativeshellscriptutils.ReadVariableAsString(ctx, scriptPath, varName)
}

// Returns true if the variable varName is defined in the global scope of the shell script scriptPath on the local machine.
//
// Variables inside functions are ignored. A variable with an empty value exists.
// The script is not changed.
//
// No root privileges are required.
func VariableExists(ctx context.Context, scriptPath string, varName string) (bool, error) {
	return nativeshellscriptutils.VariableExists(ctx, scriptPath, varName)
}

// Sets the global string variable varName of the shell script scriptPath on the local machine.
//
// If the variable does not exist it is added to the global variable declaration on top of the script.
// If the variable is defined multiple times the last definition is overwritten.
// If the variable already has the requested value the script is not changed.
//
// No root privileges are required.
func WriteStringVariable(ctx context.Context, scriptPath string, varName string, value string) error {
	return nativeshellscriptutils.WriteStringVariable(ctx, scriptPath, varName, value)
}
