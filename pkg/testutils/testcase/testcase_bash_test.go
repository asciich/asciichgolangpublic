package testcase_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testcase"
)

func TestGetScript(t *testing.T) {
	t.Run("returns script", func(t *testing.T) {
		tc := &testcase.TestCase{Script: "set -e\necho hello\n"}
		script, err := tc.GetScript()
		require.NoError(t, err)
		require.EqualValues(t, "set -e\necho hello\n", script)
	})

	t.Run("error when empty", func(t *testing.T) {
		tc := &testcase.TestCase{}
		_, err := tc.GetScript()
		require.Error(t, err)
		require.Contains(t, err.Error(), "script not set")
	})
}

func TestGetBashScript(t *testing.T) {
	t.Run("command only", func(t *testing.T) {
		tc := &testcase.TestCase{Command: "echo hello | grep -q hello"}
		script, err := tc.GetBashScript()
		require.NoError(t, err)
		require.EqualValues(t, "echo hello | grep -q hello", script)
	})

	t.Run("script only", func(t *testing.T) {
		tc := &testcase.TestCase{Script: "set -e\ntrue\n"}
		script, err := tc.GetBashScript()
		require.NoError(t, err)
		require.EqualValues(t, "set -e\ntrue\n", script)
	})

	t.Run("whitespace only command is ignored when script is set", func(t *testing.T) {
		tc := &testcase.TestCase{Command: "  ", Script: "true"}
		script, err := tc.GetBashScript()
		require.NoError(t, err)
		require.EqualValues(t, "true", script)
	})

	t.Run("error when both are set", func(t *testing.T) {
		tc := &testcase.TestCase{Command: "true", Script: "true"}
		_, err := tc.GetBashScript()
		require.Error(t, err)
	})

	t.Run("error when none is set", func(t *testing.T) {
		tc := &testcase.TestCase{}
		_, err := tc.GetBashScript()
		require.Error(t, err)
	})

	t.Run("error when only whitespace is set", func(t *testing.T) {
		tc := &testcase.TestCase{Script: " \n\t"}
		_, err := tc.GetBashScript()
		require.Error(t, err)
	})
}
