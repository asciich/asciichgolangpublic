package genericshellscriptutils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/genericshellscriptutils"
)

func Test_VariableExists(t *testing.T) {
	tests := []struct {
		name     string
		script   string
		expected bool
	}{
		{"defined", "FOO=bar\n", true},
		{"defined without trailing newline", "FOO=bar", true},
		{"defined quoted", "FOO=\"hello world\"\n", true},
		{"defined with export prefix", "export FOO=bar\n", true},
		{"defined with readonly prefix", "readonly FOO=bar\n", true},
		{"defined indented", "  FOO=bar\n", true},
		{"defined with empty value", "FOO=\n", true},
		{"defined with empty quoted value", "FOO=\"\"\n", true},
		{"defined multiple times", "FOO=1\nFOO=2\n", true},
		{"defined after a function", "f() {\n  :\n}\nFOO=1\n", true},
		{"defined after a here document", "cat <<EOF\nx\nEOF\nFOO=1\n", true},
		{"defined with windows line endings", "FOO=bar\r\n", true},
		{"empty script", "", false},
		{"other variable", "BAR=1\n", false},
		{"similar name", "FOOBAR=1\nXFOO=2\n", false},
		{"only a comment", "# FOO=1\n", false},
		{"only used not defined", "echo $FOO\n", false},
		{"only defined inside a function", "f() {\n  FOO=inner\n}\n", false},
		{"only defined inside a function with brace on next line", "f()\n{\n  FOO=inner\n}\n", false},
		{"only defined inside a function keyword", "function g {\n  FOO=inner\n}\n", false},
		{"only defined inside a here document", "cat <<EOF\nFOO=heredoc\nEOF\n", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exists, err := genericshellscriptutils.VariableExists(tt.script, "FOO")
			require.NoError(t, err)
			require.Equal(t, tt.expected, exists)
		})
	}

	t.Run("exists whenever ReadVariableAsString finds a value", func(t *testing.T) {
		scripts := []string{"FOO=1\n", "FOO=\n", "f() {\n  FOO=1\n}\n", "BAR=1\n", ""}

		for _, script := range scripts {
			_, readErr := genericshellscriptutils.ReadVariableAsString(script, "FOO")

			exists, err := genericshellscriptutils.VariableExists(script, "FOO")
			require.NoError(t, err)
			require.Equal(t, readErr == nil, exists)
		}
	})

	t.Run("exists after write and not before", func(t *testing.T) {
		script := "#!/bin/bash\necho hi\n"

		exists, err := genericshellscriptutils.VariableExists(script, "FOO")
		require.NoError(t, err)
		require.False(t, exists)

		content, _, err := genericshellscriptutils.WriteStringVariable(script, "FOO", "x")
		require.NoError(t, err)

		exists, err = genericshellscriptutils.VariableExists(content, "FOO")
		require.NoError(t, err)
		require.True(t, exists)
	})

	t.Run("invalid variable name", func(t *testing.T) {
		for _, name := range []string{"1FOO", "FOO BAR", "FOO-BAR"} {
			_, err := genericshellscriptutils.VariableExists("FOO=1\n", name)
			require.ErrorIs(t, err, genericshellscriptutils.ErrInvalidVariableName)
		}
	})

	t.Run("empty variable name", func(t *testing.T) {
		_, err := genericshellscriptutils.VariableExists("FOO=1\n", "")
		require.Error(t, err)
	})

	t.Run("unterminated quote", func(t *testing.T) {
		_, err := genericshellscriptutils.VariableExists("FOO=\"abc\n", "FOO")
		require.Error(t, err)
	})
}
