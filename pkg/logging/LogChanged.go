package logging

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/terminalcolors"
)

var overrideFunctionLogChanged func(logmessage string)

func OverrideLogChanged(overrideFunction func(logmessage string)) {
	overrideFunctionLogChanged = overrideFunction
}

func LogChanged(logmessage string) {
	if overrideFunctionLogChanged != nil {
		overrideFunctionLogChanged(logmessage)
		return
	}

	if logJsonIfEnabled(slog.LevelInfo, logmessage, slog.String(jsonEventKey, jsonEventChanged)) {
		return
	}

	if globalLogSettings.IsColorEnabled() {
		logmessage = terminalcolors.CODE_MANGENTA + logmessage + terminalcolors.CODE_NO_COLOR
	}
	Log(logmessage)
}

var overrideFunctionLogChangedf func(logmessage string, arg ...interface{})

func OverrideLogChangedf(overrideFunction func(logmessage string, arg ...interface{})) {
	overrideFunctionLogChangedf = overrideFunction
}

var overrideFunctionLogChangedByCtxf func(ctx context.Context, logmessage string, args ...interface{})

func OverrideLogChangedByCtxf(overrideFunction func(ctx context.Context, logmessage string, args ...interface{})) {
	overrideFunctionLogChangedByCtxf = overrideFunction
}

// LogChangedByCtxf logs a change using the context.
//
// The change indicator of the context is always set, even in a silent context or if an override function is installed.
func LogChangedByCtxf(ctx context.Context, logmessage string, args ...interface{}) {
	contextutils.SetChangeIndicator(ctx, true)

	if overrideFunctionLogChangedByCtxf != nil {
		overrideFunctionLogChangedByCtxf(ctx, logmessage, args...)
		return
	}

	if !contextutils.GetVerboseFromContext(ctx) {
		return
	}

	formattedMessage := formatMessage(logmessage, args...)

	recorder := getLogRecorderFromCtx(ctx)
	if recorder != nil {
		recorder.Write([]byte(formattedMessage + "\n"))
	}

	LogChanged(formattedMessage)
}

var overrideFunctionLogChangedByCtx func(ctx context.Context, logmessage string)

func OverrideLogChangedByCtx(overrideFunction func(ctx context.Context, logmessage string)) {
	overrideFunctionLogChangedByCtx = overrideFunction
}

// LogChangedByCtx logs a change using the context.
//
// The change indicator of the context is always set, even in a silent context or if an override function is installed.
func LogChangedByCtx(ctx context.Context, logmessage string) {
	contextutils.SetChangeIndicator(ctx, true)

	if overrideFunctionLogChangedByCtx != nil {
		overrideFunctionLogChangedByCtx(ctx, logmessage)
		return
	}

	if !contextutils.GetVerboseFromContext(ctx) {
		return
	}

	recorder := getLogRecorderFromCtx(ctx)
	if recorder != nil {
		recorder.Write([]byte(logmessage + "\n"))
	}

	LogChanged(logmessage)
}

func LogChangedf(logmessage string, args ...interface{}) {
	if overrideFunctionLogChangedf != nil {
		overrideFunctionLogChangedf(logmessage, args...)
		return
	}

	message := fmt.Sprintf(logmessage, args...)
	LogChanged(message)
}
