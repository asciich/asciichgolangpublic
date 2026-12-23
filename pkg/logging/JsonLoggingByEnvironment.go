package logging

import (
	"errors"
	"os"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// EnvironmentVariableLogFormat is the name of the environment variable which selects the log format.
const EnvironmentVariableLogFormat = "LOG_FORMAT"

const (
	logFormatJson = "json"
	logFormatText = "text"
)

// ErrInvalidLogFormat is returned (wrapped) if the environment variable LOG_FORMAT has an unsupported value.
// Use errors.Is to check for it.
var ErrInvalidLogFormat = errors.New("invalid log format")

// EnableJsonLoggingByEnvironment enables the JSON logging if the environment variable LOG_FORMAT requests it.
//
// Supported values of LOG_FORMAT (case insensitive, surrounding whitespace is ignored):
//   - "json": enables the JSON logging, see EnableJsonLogging. Nothing changes if the JSON logging is already enabled.
//   - "text": the default text logging is requested. Nothing is changed. This function never disables the JSON logging.
//   - unset or empty: nothing is changed.
//
// Any other value returns an error wrapping ErrInvalidLogFormat and leaves the logging unchanged.
//
// This function is meant to be called once at startup. It does not log anything itself.
// The environment is read only by this function and never implicitly by the package.
func EnableJsonLoggingByEnvironment() error {
	// os.LookupEnv is used directly since the environmentvariables package logs using this package.
	value, found := os.LookupEnv(EnvironmentVariableLogFormat)
	if !found {
		return nil
	}

	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", logFormatText:
		return nil
	case logFormatJson:
		if IsJsonLoggingEnabled() {
			return nil
		}

		EnableJsonLogging()

		return nil
	default:
		return tracederrors.TracedErrorf(
			"The environment variable '%s' has the unsupported value '%s'. Supported values are '%s' and '%s': %w",
			EnvironmentVariableLogFormat,
			value,
			logFormatJson,
			logFormatText,
			ErrInvalidLogFormat,
		)
	}
}
