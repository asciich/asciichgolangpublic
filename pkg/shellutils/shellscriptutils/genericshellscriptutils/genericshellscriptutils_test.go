package genericshellscriptutils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/genericshellscriptutils"
)

func Test_ReadVariableAsString(t *testing.T) {
	tests := []struct {
		name     string
		script   string
		expected string
	}{
		{"unquoted", "FOO=bar\n", "bar"},
		{"double quoted", "FOO=\"hello world\"\n", "hello world"},
		{"single quoted", "FOO='hello world'\n", "hello world"},
		{"mixed quoting", "FOO='it'\"'\"'s'\n", "it's"},
		{"export prefix and comment", "export FOO=bar # comment\n", "bar"},
		{"readonly prefix", "readonly FOO=bar\n", "bar"},
		{"indented", "  FOO=bar\n", "bar"},
		{"empty", "FOO=\n", ""},
		{"empty quoted", "FOO=\"\"\n", ""},
		{"command substitution is not executed", "FOO=$(echo a b)\n", "$(echo a b)"},
		{"no variable expansion", "FOO=\"$HOME/bin\"\n", "$HOME/bin"},
		{"escaped dollar", "FOO=\"\\$HOME\"\n", "$HOME"},
		{"hash inside a word is no comment", "FOO=a#b\n", "a#b"},
		{"semicolon ends the value", "FOO=a; echo hi\n", "a"},
		{"last definition wins", "FOO=1\nFOO=2\n", "2"},
		{"last definition wins with other variables between", "FOO=1\nBAR=x\nFOO=3\n", "3"},
		{"function body is ignored", "FOO=global\nf() {\n  FOO=inner\n}\n", "global"},
		{"function with brace on next line is ignored", "FOO=global\nf()\n{\n  FOO=inner\n}\n", "global"},
		{"function keyword is ignored", "FOO=global\nfunction g {\n  FOO=inner\n}\n", "global"},
		{"global after one line function", "f() { FOO=inner; }\nFOO=after\n", "after"},
		{"balanced braces in function", "FOO=global\nf() {\n  if true; then\n    echo ${HOME}\n  fi\n  FOO=inner\n}\n", "global"},
		{"here document is ignored", "FOO=top\ncat <<EOF\nFOO=heredoc\nEOF\n", "top"},
		{"quoted here document is ignored", "FOO=top\ncat <<'EOF'\nFOO=heredoc\nEOF\nFOO=after\n", "after"},
		{"similar names are not mixed up", "FOOBAR=1\nFOO=2\n", "2"},
		{"no trailing newline", "FOO=bar", "bar"},
		{"windows line endings", "FOO=bar\r\n", "bar"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value, err := genericshellscriptutils.ReadVariableAsString(tt.script, "FOO")
			require.NoError(t, err)
			require.Equal(t, tt.expected, value)
		})
	}

	t.Run("not defined", func(t *testing.T) {
		_, err := genericshellscriptutils.ReadVariableAsString("BAR=1\n", "FOO")
		require.ErrorIs(t, err, genericshellscriptutils.ErrVariableNotFound)
	})

	t.Run("empty script", func(t *testing.T) {
		_, err := genericshellscriptutils.ReadVariableAsString("", "FOO")
		require.ErrorIs(t, err, genericshellscriptutils.ErrVariableNotFound)
	})

	t.Run("only defined inside a function", func(t *testing.T) {
		_, err := genericshellscriptutils.ReadVariableAsString("f() {\n  FOO=inner\n}\n", "FOO")
		require.ErrorIs(t, err, genericshellscriptutils.ErrVariableNotFound)
	})

	t.Run("only a similar name is defined", func(t *testing.T) {
		_, err := genericshellscriptutils.ReadVariableAsString("FOOBAR=1\n", "FOO")
		require.ErrorIs(t, err, genericshellscriptutils.ErrVariableNotFound)
	})

	t.Run("invalid variable name", func(t *testing.T) {
		for _, name := range []string{"1FOO", "FOO BAR", "FOO-BAR"} {
			_, err := genericshellscriptutils.ReadVariableAsString("FOO=1\n", name)
			require.ErrorIs(t, err, genericshellscriptutils.ErrInvalidVariableName)
		}
	})

	t.Run("empty variable name", func(t *testing.T) {
		_, err := genericshellscriptutils.ReadVariableAsString("FOO=1\n", "")
		require.Error(t, err)
	})

	t.Run("unterminated quote", func(t *testing.T) {
		_, err := genericshellscriptutils.ReadVariableAsString("FOO=\"abc\n", "FOO")
		require.Error(t, err)
	})
}

func Test_WriteStringVariable(t *testing.T) {
	tests := []struct {
		name            string
		script          string
		value           string
		expected        string
		expectedChanged bool
	}{
		{
			name:            "update existing",
			script:          "#!/bin/bash\nFOO=old\necho hi\n",
			value:           "new",
			expected:        "#!/bin/bash\nFOO='new'\necho hi\n",
			expectedChanged: true,
		},
		{
			name:            "keep prefix and trailing comment",
			script:          "export FOO=\"old\" # keep\n",
			value:           "new",
			expected:        "export FOO='new' # keep\n",
			expectedChanged: true,
		},
		{
			name:            "overwrite only the last definition",
			script:          "FOO=1\nFOO=2\n",
			value:           "3",
			expected:        "FOO=1\nFOO='3'\n",
			expectedChanged: true,
		},
		{
			name:            "unchanged if value is the same",
			script:          "FOO=bar\n",
			value:           "bar",
			expected:        "FOO=bar\n",
			expectedChanged: false,
		},
		{
			name:            "unchanged if value is the same but quoted",
			script:          "FOO=\"bar\"\n",
			value:           "bar",
			expected:        "FOO=\"bar\"\n",
			expectedChanged: false,
		},
		{
			name:            "insert after last assignment of the header",
			script:          "#!/bin/bash\nA=1\nB=2\n\necho hi\n",
			value:           "x",
			expected:        "#!/bin/bash\nA=1\nB=2\nFOO='x'\n\necho hi\n",
			expectedChanged: true,
		},
		{
			name:            "insert without shebang after assignments",
			script:          "A=1\necho hi\n",
			value:           "x",
			expected:        "A=1\nFOO='x'\necho hi\n",
			expectedChanged: true,
		},
		{
			name:            "insert after shebang",
			script:          "#!/bin/bash\necho hi\n",
			value:           "x",
			expected:        "#!/bin/bash\nFOO='x'\n\necho hi\n",
			expectedChanged: true,
		},
		{
			name:            "insert after leading comment block",
			script:          "#!/bin/bash\n# Description\n\necho hi\n",
			value:           "x",
			expected:        "#!/bin/bash\n# Description\n\nFOO='x'\n\necho hi\n",
			expectedChanged: true,
		},
		{
			name:            "insert after set",
			script:          "#!/bin/bash\nset -euo pipefail\n\nmain() {\n  :\n}\n",
			value:           "x",
			expected:        "#!/bin/bash\nset -euo pipefail\nFOO='x'\n\nmain() {\n  :\n}\n",
			expectedChanged: true,
		},
		{
			name:            "insert into empty script",
			script:          "",
			value:           "x",
			expected:        "FOO='x'\n",
			expectedChanged: true,
		},
		{
			name:            "variable only defined inside a function is added globally",
			script:          "f() {\n  FOO=inner\n}\n",
			value:           "x",
			expected:        "FOO='x'\n\nf() {\n  FOO=inner\n}\n",
			expectedChanged: true,
		},
		{
			name:            "no trailing newline is kept",
			script:          "FOO=a",
			value:           "b",
			expected:        "FOO='b'",
			expectedChanged: true,
		},
		{
			name:            "indentation is kept",
			script:          "if x; then\n  FOO=a\nfi\n",
			value:           "b",
			expected:        "if x; then\n  FOO='b'\nfi\n",
			expectedChanged: true,
		},
		{
			name:            "single quote in value",
			script:          "FOO=a\n",
			value:           "it's",
			expected:        "FOO='it'\\''s'\n",
			expectedChanged: true,
		},
		{
			name:            "empty value",
			script:          "FOO=a\n",
			value:           "",
			expected:        "FOO=''\n",
			expectedChanged: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			content, changed, err := genericshellscriptutils.WriteStringVariable(tt.script, "FOO", tt.value)
			require.NoError(t, err)
			require.Equal(t, tt.expected, content)
			require.Equal(t, tt.expectedChanged, changed)
		})
	}

	t.Run("second write is idempotent", func(t *testing.T) {
		content, changed, err := genericshellscriptutils.WriteStringVariable("#!/bin/bash\necho hi\n", "FOO", "x")
		require.NoError(t, err)
		require.True(t, changed)

		again, changed, err := genericshellscriptutils.WriteStringVariable(content, "FOO", "x")
		require.NoError(t, err)
		require.False(t, changed)
		require.Equal(t, content, again)
	})

	t.Run("written values can be read back", func(t *testing.T) {
		values := []string{
			"",
			"simple",
			"with space",
			"it's",
			"say \"hi\"",
			"$HOME and $(whoami) and `id`",
			"back\\slash",
			"a;b # not a comment",
			"äöü",
		}

		for _, value := range values {
			for _, script := range []string{"", "FOO=old\n", "#!/bin/sh\necho hi\n"} {
				content, _, err := genericshellscriptutils.WriteStringVariable(script, "FOO", value)
				require.NoError(t, err)

				read, err := genericshellscriptutils.ReadVariableAsString(content, "FOO")
				require.NoError(t, err)
				require.Equal(t, value, read)
			}
		}
	})

	t.Run("value with line break is rejected", func(t *testing.T) {
		_, _, err := genericshellscriptutils.WriteStringVariable("", "FOO", "a\nb")
		require.Error(t, err)
	})

	t.Run("invalid variable name", func(t *testing.T) {
		_, _, err := genericshellscriptutils.WriteStringVariable("", "1FOO", "a")
		require.ErrorIs(t, err, genericshellscriptutils.ErrInvalidVariableName)
	})

	t.Run("empty variable name", func(t *testing.T) {
		_, _, err := genericshellscriptutils.WriteStringVariable("", "", "a")
		require.Error(t, err)
	})
}
