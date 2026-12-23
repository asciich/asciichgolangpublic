package logging_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
)

func Test_LogFatalWithTracef(t *testing.T) {
	t.Run("override replaces the default and the default is not executed", func(t *testing.T) {
		// LogFatal is overridden as well to protect the test process from os.Exit
		// in case the default implementation is executed by mistake.
		fatalCalled := false
		logging.OverrideLogFatal(func(logmessage string) {
			fatalCalled = true
		})
		defer logging.OverrideLogFatal(nil)

		var gotMessage string
		var gotArgs []interface{}
		logging.OverrideLogFatalWithTracef(func(logmessage string, args ...interface{}) {
			gotMessage = logmessage
			gotArgs = args
		})
		defer logging.OverrideLogFatalWithTracef(nil)

		logging.LogFatalWithTracef("failed: %d", 3)

		require.Equal(t, "failed: %d", gotMessage)
		require.Equal(t, []interface{}{3}, gotArgs)
		require.False(t, fatalCalled)
	})

	t.Run("without override a traced error is logged as fatal", func(t *testing.T) {
		var fatalMessage string
		logging.OverrideLogFatal(func(logmessage string) {
			fatalMessage = logmessage
		})
		defer logging.OverrideLogFatal(nil)

		logging.LogFatalWithTracef("failed: %d", 3)

		require.Contains(t, fatalMessage, "failed: 3")
	})
}

func Test_LogGoErrorFatalWithTrace(t *testing.T) {
	t.Run("error message is part of the fatal message", func(t *testing.T) {
		var fatalMessage string
		logging.OverrideLogFatal(func(logmessage string) {
			fatalMessage = logmessage
		})
		defer logging.OverrideLogFatal(nil)

		logging.LogGoErrorFatalWithTrace(errors.New("boom"))

		require.Contains(t, fatalMessage, "boom")
	})
}
