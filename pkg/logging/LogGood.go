package logging

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/terminalcolors"
)

var overrideFunctionLogGood func(logmessage string)

func OverrideLogGood(overrideFunction func(logmessage string)) {
	overrideFunctionLogGood = overrideFunction
}

func LogGood(logmessage string) {
	if overrideFunctionLogGood != nil {
		overrideFunctionLogGood(logmessage)
		return
	}

	if logJsonIfEnabled(slog.LevelInfo, logmessage, slog.String(jsonEventKey, jsonEventGood)) {
		return
	}

	if globalLogSettings.IsColorEnabled() {
		logmessage = terminalcolors.CODE_GREEN + logmessage + terminalcolors.CODE_NO_COLOR
	}
	LogInfo(logmessage)
}

var overrideFunctionLogGoodByCtxf func(ctx context.Context, logmessage string, args ...interface{})

func OverrideLogGoodByCtxf(overrideFunction func(ctx context.Context, logmessage string, args ...interface{})) {
	overrideFunctionLogGoodByCtxf = overrideFunction
}

func LogGoodByCtxf(ctx context.Context, logmessage string, args ...interface{}) {
	if overrideFunctionLogGoodByCtxf != nil {
		overrideFunctionLogGoodByCtxf(ctx, logmessage, args...)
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

	LogGood(formattedMessage)
}

var overrideFunctionLogGoodByCtx func(ctx context.Context, logmessage string)

func OverrideLogGoodByCtx(overrideFunction func(ctx context.Context, logmessage string)) {
	overrideFunctionLogGoodByCtx = overrideFunction
}

func LogGoodByCtx(ctx context.Context, logmessage string) {
	if overrideFunctionLogGoodByCtx != nil {
		overrideFunctionLogGoodByCtx(ctx, logmessage)
		return
	}

	if !contextutils.GetVerboseFromContext(ctx) {
		return
	}

	recorder := getLogRecorderFromCtx(ctx)
	if recorder != nil {
		recorder.Write([]byte(logmessage + "\n"))
	}

	LogGood(logmessage)
}

var overrideFunctionLogGoodf func(logmessage string, args ...interface{})

func OverrideLogGoodf(overrideFunction func(logmessage string, args ...interface{})) {
	overrideFunctionLogGoodf = overrideFunction
}

func LogGoodf(logmessage string, args ...interface{}) {
	if overrideFunctionLogGoodf != nil {
		overrideFunctionLogGoodf(logmessage, args...)
		return
	}

	message := fmt.Sprintf(logmessage, args...)
	LogGood(message)
}
