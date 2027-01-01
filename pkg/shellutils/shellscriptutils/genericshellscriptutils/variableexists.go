package genericshellscriptutils

import "errors"

// Returns true if the global variable varName is defined in the content of a shell script.
//
// Uses the same rules as ReadVariableAsString:
// Variables inside functions and here-documents are ignored and a variable with an empty value exists.
// A definition whose value can not be parsed returns an error.
func VariableExists(scriptContent string, varName string) (bool, error) {
	_, err := ReadVariableAsString(scriptContent, varName)
	if err != nil {
		if errors.Is(err, ErrVariableNotFound) {
			return false, nil
		}

		return false, err
	}

	return true, nil
}
