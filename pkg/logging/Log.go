package logging

import (
	"context"
	"log"
	"log/slog"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
)

var overrideFunctionLog func(logmessage string)

func OverrideLog(overrideFunction func(logmessage string)) {
	overrideFunctionLog = overrideFunction
}

func Log(logmessage string) {
	if overrideFunctionLog != nil {
		overrideFunctionLog(logmessage)
		return
	}

	if logJsonIfEnabled(slog.LevelInfo, logmessage) {
		return
	}

	log.Println(logmessage)

	for _, l := range globalLoggers {
		l.Println(logmessage)
	}
}

// LogByCtx logs a message using context. If the context is not verbose nothing is logged and nothing is recorded.
// If the context contains a LogRecorder, the message will be captured in addition to being emitted normally.
func LogByCtx(ctx context.Context, logmessage string) {
	if !contextutils.GetVerboseFromContext(ctx) {
		return
	}

	recorder := getLogRecorderFromCtx(ctx)
	if recorder != nil {
		recorder.Write([]byte(logmessage + "\n"))
	}

	Log(logmessage)
}
