package logging

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/datatypes/stringsutils"
)

var overrideFunctionLogInfo func(logmessage string)

func OverrideLogInfo(overrideFunction func(logmessage string)) {
	overrideFunctionLogInfo = overrideFunction
}

func LogInfo(logmessage string) {
	if overrideFunctionLogInfo != nil {
		overrideFunctionLogInfo(logmessage)
		return
	}

	Log(logmessage)
}

var overrideFunctionLogInfof func(logmessage string, args ...interface{})

func OverrideLogInfof(overrideFunction func(logmessage string, args ...interface{})) {
	overrideFunctionLogInfof = overrideFunction
}

func LogInfof(logmessage string, args ...interface{}) {
	if overrideFunctionLogInfof != nil {
		overrideFunctionLogInfof(logmessage, args...)
		return
	}

	message := fmt.Sprintf(logmessage, args...)
	LogInfo(message)
}

var overrideFunctionLogInfoByCtx func(ctx context.Context, logmessage string)

func OverrideLogInfoByCtx(overrideFunction func(ctx context.Context, logmessage string)) {
	overrideFunctionLogInfoByCtx = overrideFunction
}

func LogInfoByCtx(ctx context.Context, logmessage string) {
	if overrideFunctionLogInfoByCtx != nil {
		overrideFunctionLogInfoByCtx(ctx, logmessage)
		return
	}

	if !contextutils.GetVerboseFromContext(ctx) {
		return
	}

	recorder := getLogRecorderFromCtx(ctx)
	if recorder != nil {
		recorder.Write([]byte(logmessage + "\n"))
	}

	logLinePrefix := contextutils.GetLogLinePrefixFromCtx(ctx)
	if logLinePrefix == "" {
		LogInfo(logmessage)
	} else {
		LogInfoWithLinePrefix(logmessage, logLinePrefix)
	}
}

var overrideFunctionLogInfoByCtxf func(ctx context.Context, logmessage string, args ...interface{})

func OverrideLogInfoByCtxf(overrideFunction func(ctx context.Context, logmessage string, args ...interface{})) {
	overrideFunctionLogInfoByCtxf = overrideFunction
}

func LogInfoByCtxf(ctx context.Context, logmessage string, args ...interface{}) {
	if overrideFunctionLogInfoByCtxf != nil {
		overrideFunctionLogInfoByCtxf(ctx, logmessage, args...)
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

	logLinePrefix := contextutils.GetLogLinePrefixFromCtx(ctx)
	if logLinePrefix == "" {
		LogInfo(formattedMessage)
	} else {
		LogInfoWithLinePrefix(formattedMessage, logLinePrefix)
	}
}

var overrideFunctionLogInfoWithLinePrefix func(logmessage string, logLinePrefix string)

func OverrideLogInfoWithLinePrefix(overrideFunction func(logmessage string, logLinePrefix string)) {
	overrideFunctionLogInfoWithLinePrefix = overrideFunction
}

func LogInfoWithLinePrefix(logmessage string, logLinePrefix string) {
	if overrideFunctionLogInfoWithLinePrefix != nil {
		overrideFunctionLogInfoWithLinePrefix(logmessage, logLinePrefix)
		return
	}

	// In JSON mode the prefix is a separate field and the message stays unchanged.
	if logJsonIfEnabled(slog.LevelInfo, logmessage, slog.String(jsonPrefixKey, logLinePrefix)) {
		return
	}

	LogInfo(stringsutils.AddLinePrefix(logmessage, logLinePrefix+": "))
}

func LogInfoWithLinePrefixf(logmessage string, logLinePrefix string, args ...interface{}) {
	LogInfoWithLinePrefix(formatMessage(logmessage, args...), logLinePrefix)
}
