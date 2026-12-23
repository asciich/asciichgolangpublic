package logging

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/terminalcolors"
)

var overrideFunctionLogWarn func(logmessage string)

func OverrideLogWarn(overrideFunction func(logmessage string)) {
	overrideFunctionLogWarn = overrideFunction
}

func LogWarn(logmessage string) {
	if overrideFunctionLogWarn != nil {
		overrideFunctionLogWarn(logmessage)
		return
	}

	if logJsonIfEnabled(slog.LevelWarn, logmessage) {
		return
	}

	if globalLogSettings.IsColorEnabled() {
		logmessage = terminalcolors.CODE_YELLOW + logmessage + terminalcolors.CODE_NO_COLOR
	}
	Log(logmessage)
}

var overrideFunctionLogWarnf func(logmessage string, args ...interface{})

func OverrideLogWarnf(overrideFunction func(logmessage string, args ...interface{})) {
	overrideFunctionLogWarnf = overrideFunction
}

func LogWarnf(logmessage string, args ...interface{}) {
	if overrideFunctionLogWarnf != nil {
		overrideFunctionLogWarnf(logmessage, args...)
		return
	}

	message := fmt.Sprintf(logmessage, args...)
	LogWarn(message)
}

var overrideFunctionLogWarnByCtx func(ctx context.Context, logmessage string)

func OverrideLogWarnByCtx(overrideFunction func(ctx context.Context, logmessage string)) {
	overrideFunctionLogWarnByCtx = overrideFunction
}

func LogWarnByCtx(ctx context.Context, logmessage string) {
	if overrideFunctionLogWarnByCtx != nil {
		overrideFunctionLogWarnByCtx(ctx, logmessage)
		return
	}

	if !contextutils.GetVerboseFromContext(ctx) {
		return
	}

	recorder := getLogRecorderFromCtx(ctx)
	if recorder != nil {
		recorder.Write([]byte(logmessage + "\n"))
	}

	LogWarn(logmessage)
}

var overrideFunctionLogWarnByCtxf func(ctx context.Context, logmessage string, args ...interface{})

func OverrideLogWarnByCtxf(overrideFunction func(ctx context.Context, logmessage string, args ...interface{})) {
	overrideFunctionLogWarnByCtxf = overrideFunction
}

func LogWarnByCtxf(ctx context.Context, logmessage string, args ...interface{}) {
	if overrideFunctionLogWarnByCtxf != nil {
		overrideFunctionLogWarnByCtxf(ctx, logmessage, args...)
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

	LogWarn(formattedMessage)
}
