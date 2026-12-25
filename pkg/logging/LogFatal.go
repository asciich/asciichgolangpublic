package logging

import (
	"errors"
	"fmt"
	"os"

	"github.com/asciich/asciichgolangpublic/pkg/opentelemetryutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/terminalcolors"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

var overrideFunctionLogFatal func(logmessage string)

func OverrideLogFatal(overrideFunction func(logmessage string)) {
	overrideFunctionLogFatal = overrideFunction
}

// finishOpenTelemetryRun ends the OpenTelemetry run before the process exits.
//
// os.Exit does not run deferred functions. Without this call the root span of a failed run
// would never be ended and exported.
// The error is ignored on purpose: the process terminates anyway and there is no meaningful way to handle it.
func finishOpenTelemetryRun(logmessage string) {
	_ = opentelemetryutils.Finish(errors.New(logmessage))
}

func LogFatal(logmessage string) {
	if overrideFunctionLogFatal != nil {
		overrideFunctionLogFatal(logmessage)
		return
	}

	if logJsonIfEnabled(jsonLevelFatal, logmessage) {
		// The JSON line is written synchronously (no buffering) so it is not lost by the exit.
		finishOpenTelemetryRun(logmessage)
		os.Exit(1)
	}

	if globalLogSettings.IsColorEnabled() {
		logmessage = terminalcolors.CODE_RED + logmessage + terminalcolors.CODE_NO_COLOR
	}
	Log(logmessage)
	finishOpenTelemetryRun(logmessage)
	os.Exit(1)
}

var overrideFunctionLogFatalWithTrace func(errorMessageOrError interface{})

func OverrideLogFatalWithTrace(overrideFunction func(errorMessageOrError interface{})) {
	overrideFunctionLogFatalWithTrace = overrideFunction
}

func LogFatalWithTrace(errorMessageOrError interface{}) {
	if overrideFunctionLogFatalWithTrace != nil {
		overrideFunctionLogFatalWithTrace(errorMessageOrError)
		return
	}
	LogGoErrorFatal(tracederrors.TracedError(errorMessageOrError))
}

var overrideFunctionLogFatalWithTracef func(logmessage string, args ...interface{})

func OverrideLogFatalWithTracef(overrideFunction func(logmessage string, args ...interface{})) {
	overrideFunctionLogFatalWithTracef = overrideFunction
}

func LogFatalWithTracef(logmessage string, args ...interface{}) {
	if overrideFunctionLogFatalWithTracef != nil {
		overrideFunctionLogFatalWithTracef(logmessage, args...)
		return
	}

	message := fmt.Sprintf(logmessage, args...)
	LogFatalWithTrace(message)
}

var overrideFunctionLogFatalf func(logmessage string, args ...interface{})

func OverrideLogFatalf(overrideFunction func(logmessage string, args ...interface{})) {
	overrideFunctionLogFatalf = overrideFunction
}

func LogFatalf(logmessage string, args ...interface{}) {
	if overrideFunctionLogFatalf != nil {
		overrideFunctionLogFatalf(logmessage, args...)
		return
	}

	message := fmt.Sprintf(logmessage, args...)
	LogFatal(message)
}
