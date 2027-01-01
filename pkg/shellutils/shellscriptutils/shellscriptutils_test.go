package shellscriptutils_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/commandexecutorshellscriptutils"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shellscriptutils/nativeshellscriptutils"
)

type shellScriptUtilsImplementation struct {
	Name                 string
	ReadVariableAsString func(ctx context.Context, scriptPath string, varName string) (string, error)
	VariableExists       func(ctx context.Context, scriptPath string, varName string) (bool, error)
	WriteStringVariable  func(ctx context.Context, scriptPath string, varName string, value string) error
}

func getShellScriptUtilsImplementations() []shellScriptUtilsImplementation {
	execExecutor := commandexecutorexecoo.Exec()
	bashExecutor := commandexecutorbashoo.Bash()

	return []shellScriptUtilsImplementation{
		{
			Name:                 "convenience",
			ReadVariableAsString: shellscriptutils.ReadVariableAsString,
			VariableExists:       shellscriptutils.VariableExists,
			WriteStringVariable:  shellscriptutils.WriteStringVariable,
		},
		{
			Name:                 "native",
			ReadVariableAsString: nativeshellscriptutils.ReadVariableAsString,
			VariableExists:       nativeshellscriptutils.VariableExists,
			WriteStringVariable:  nativeshellscriptutils.WriteStringVariable,
		},
		{
			Name: "commandexecutor_exec",
			ReadVariableAsString: func(ctx context.Context, scriptPath string, varName string) (string, error) {
				return commandexecutorshellscriptutils.ReadVariableAsString(ctx, execExecutor, scriptPath, varName)
			},
			VariableExists: func(ctx context.Context, scriptPath string, varName string) (bool, error) {
				return commandexecutorshellscriptutils.VariableExists(ctx, execExecutor, scriptPath, varName)
			},
			WriteStringVariable: func(ctx context.Context, scriptPath string, varName string, value string) error {
				return commandexecutorshellscriptutils.WriteStringVariable(ctx, execExecutor, scriptPath, varName, value)
			},
		},
		{
			Name: "commandexecutor_bash",
			ReadVariableAsString: func(ctx context.Context, scriptPath string, varName string) (string, error) {
				return commandexecutorshellscriptutils.ReadVariableAsString(ctx, bashExecutor, scriptPath, varName)
			},
			VariableExists: func(ctx context.Context, scriptPath string, varName string) (bool, error) {
				return commandexecutorshellscriptutils.VariableExists(ctx, bashExecutor, scriptPath, varName)
			},
			WriteStringVariable: func(ctx context.Context, scriptPath string, varName string, value string) error {
				return commandexecutorshellscriptutils.WriteStringVariable(ctx, bashExecutor, scriptPath, varName, value)
			},
		},
	}
}

func createTestScript(t *testing.T, content string) string {
	t.Helper()

	scriptPath := filepath.Join(t.TempDir(), "script.sh")

	err := os.WriteFile(scriptPath, []byte(content), 0o755)
	require.NoError(t, err)

	return scriptPath
}

func readTestScript(t *testing.T, scriptPath string) string {
	t.Helper()

	content, err := os.ReadFile(scriptPath)
	require.NoError(t, err)

	return string(content)
}

func Test_ReadVariableAsString(t *testing.T) {
	implementations := getShellScriptUtilsImplementations()

	for _, impl := range implementations {
		t.Run(impl.Name+"_reads a quoted value", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "#!/bin/bash\nFOO=\"hello world\"\n\necho hi\n")

			value, err := impl.ReadVariableAsString(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.Equal(t, "hello world", value)
		})

		t.Run(impl.Name+"_last definition wins", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\nBAR=x\nFOO=2\n")

			value, err := impl.ReadVariableAsString(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.Equal(t, "2", value)
		})

		t.Run(impl.Name+"_variables inside functions are ignored", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=global\n\nf() {\n  FOO=inner\n}\n")

			value, err := impl.ReadVariableAsString(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.Equal(t, "global", value)
		})

		t.Run(impl.Name+"_variable not defined", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "BAR=1\n")

			_, err := impl.ReadVariableAsString(ctx, scriptPath, "FOO")
			require.ErrorIs(t, err, shellscriptutils.ErrVariableNotFound)
		})

		t.Run(impl.Name+"_invalid variable name", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\n")

			_, err := impl.ReadVariableAsString(ctx, scriptPath, "1FOO")
			require.ErrorIs(t, err, shellscriptutils.ErrInvalidVariableName)
		})

		t.Run(impl.Name+"_script does not exist", func(t *testing.T) {
			ctx := context.Background()

			_, err := impl.ReadVariableAsString(ctx, filepath.Join(t.TempDir(), "does-not-exist.sh"), "FOO")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_empty script path", func(t *testing.T) {
			ctx := context.Background()

			_, err := impl.ReadVariableAsString(ctx, "", "FOO")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_empty variable name", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\n")

			_, err := impl.ReadVariableAsString(ctx, scriptPath, "")
			require.Error(t, err)
		})
	}
}

func Test_VariableExists(t *testing.T) {
	implementations := getShellScriptUtilsImplementations()

	for _, impl := range implementations {
		t.Run(impl.Name+"_defined variable exists", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "#!/bin/bash\nFOO=\"hello world\"\n\necho hi\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.True(t, exists)
		})

		t.Run(impl.Name+"_variable with export prefix exists", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "export FOO=bar # comment\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.True(t, exists)
		})

		t.Run(impl.Name+"_variable with empty value exists", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.True(t, exists)
		})

		t.Run(impl.Name+"_variable defined multiple times exists", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\nFOO=2\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.True(t, exists)
		})

		t.Run(impl.Name+"_undefined variable does not exist", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "BAR=1\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.False(t, exists)
		})

		t.Run(impl.Name+"_empty script does not contain the variable", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.False(t, exists)
		})

		t.Run(impl.Name+"_variable only defined inside a function does not exist", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "f() {\n  FOO=inner\n}\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.False(t, exists)
		})

		t.Run(impl.Name+"_similar variable name does not match", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOOBAR=1\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.False(t, exists)
		})

		t.Run(impl.Name+"_does not change the script", func(t *testing.T) {
			ctx := context.Background()
			content := "#!/bin/bash\nFOO=old\necho hi\n"
			scriptPath := createTestScript(t, content)

			for _, varName := range []string{"FOO", "BAR"} {
				_, err := impl.VariableExists(ctx, scriptPath, varName)
				require.NoError(t, err)
			}

			require.Equal(t, content, readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_variable exists after it was written", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "#!/bin/bash\necho hi\n")

			exists, err := impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.False(t, exists)

			err = impl.WriteStringVariable(ctx, scriptPath, "FOO", "x")
			require.NoError(t, err)

			exists, err = impl.VariableExists(ctx, scriptPath, "FOO")
			require.NoError(t, err)
			require.True(t, exists)
		})

		t.Run(impl.Name+"_script does not exist", func(t *testing.T) {
			ctx := context.Background()

			_, err := impl.VariableExists(ctx, filepath.Join(t.TempDir(), "does-not-exist.sh"), "FOO")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_invalid variable name", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\n")

			_, err := impl.VariableExists(ctx, scriptPath, "1FOO")
			require.ErrorIs(t, err, shellscriptutils.ErrInvalidVariableName)
		})

		t.Run(impl.Name+"_empty script path", func(t *testing.T) {
			ctx := context.Background()

			_, err := impl.VariableExists(ctx, "", "FOO")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_empty variable name", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\n")

			_, err := impl.VariableExists(ctx, scriptPath, "")
			require.Error(t, err)
		})
	}
}

func Test_WriteStringVariable(t *testing.T) {
	implementations := getShellScriptUtilsImplementations()

	for _, impl := range implementations {
		t.Run(impl.Name+"_overwrites an existing variable", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "#!/bin/bash\nFOO=old\necho hi\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "new")
			require.NoError(t, err)
			require.Equal(t, "#!/bin/bash\nFOO='new'\necho hi\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_overwrites only the last definition", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\nFOO=2\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "3")
			require.NoError(t, err)
			require.Equal(t, "FOO=1\nFOO='3'\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_adds a missing variable to the header", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "#!/bin/bash\nA=1\n\necho hi\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "x")
			require.NoError(t, err)
			require.Equal(t, "#!/bin/bash\nA=1\nFOO='x'\n\necho hi\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_variable inside a function is not overwritten", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "f() {\n  FOO=inner\n}\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "x")
			require.NoError(t, err)
			require.Equal(t, "FOO='x'\n\nf() {\n  FOO=inner\n}\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_is idempotent", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "#!/bin/bash\necho hi\n")

			for range 2 {
				err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "x")
				require.NoError(t, err)
			}

			require.Equal(t, "#!/bin/bash\nFOO='x'\n\necho hi\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_unchanged value does not touch the script", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=\"bar\"\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "bar")
			require.NoError(t, err)
			require.Equal(t, "FOO=\"bar\"\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_written value can be read back", func(t *testing.T) {
			ctx := context.Background()

			values := []string{
				"",
				"hello world",
				"it's",
				"say \"hi\"",
				"$HOME and $(whoami) and `id`",
				"back\\slash",
				"a;b # not a comment",
				"äöü",
			}

			for _, value := range values {
				scriptPath := createTestScript(t, "#!/bin/bash\nFOO=old\n")

				err := impl.WriteStringVariable(ctx, scriptPath, "FOO", value)
				require.NoError(t, err)

				read, err := impl.ReadVariableAsString(ctx, scriptPath, "FOO")
				require.NoError(t, err)
				require.Equal(t, value, read)
			}
		})

		t.Run(impl.Name+"_file permissions are kept", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=old\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "new")
			require.NoError(t, err)

			info, err := os.Stat(scriptPath)
			require.NoError(t, err)
			require.Equal(t, os.FileMode(0o755), info.Mode().Perm())
		})

		t.Run(impl.Name+"_script does not exist", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := filepath.Join(t.TempDir(), "does-not-exist.sh")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "x")
			require.Error(t, err)

			_, err = os.Stat(scriptPath)
			require.Error(t, err, "the script must not be created")
		})

		t.Run(impl.Name+"_invalid variable name", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO-BAR", "x")
			require.ErrorIs(t, err, shellscriptutils.ErrInvalidVariableName)
			require.Equal(t, "FOO=1\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_value with line break is rejected", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "FOO", "a\nb")
			require.Error(t, err)
			require.Equal(t, "FOO=1\n", readTestScript(t, scriptPath))
		})

		t.Run(impl.Name+"_empty script path", func(t *testing.T) {
			ctx := context.Background()

			err := impl.WriteStringVariable(ctx, "", "FOO", "x")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_empty variable name", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, "FOO=1\n")

			err := impl.WriteStringVariable(ctx, scriptPath, "", "x")
			require.Error(t, err)
		})
	}
}

func Test_AllImplementationsReturnTheSameResult(t *testing.T) {
	implementations := getShellScriptUtilsImplementations()

	const script = "#!/bin/bash\n# Description\n\nset -euo pipefail\nA=1\nexport B=\"two words\" # comment\n\nmain() {\n  A=inner\n  INNER_ONLY=1\n}\n\nmain\n"

	steps := []struct {
		varName string
		value   string
	}{
		{"A", "changed"},
		{"B", "it's"},
		{"NEW", "$HOME"},
		{"NEW", "second"},
		{"EMPTY", ""},
	}

	expectedContent := ""
	expectedValues := map[string]string{}
	expectedExists := map[string]bool{}

	for i, impl := range implementations {
		t.Run(impl.Name+"_same result as the first implementation", func(t *testing.T) {
			ctx := context.Background()
			scriptPath := createTestScript(t, script)

			for _, step := range steps {
				err := impl.WriteStringVariable(ctx, scriptPath, step.varName, step.value)
				require.NoError(t, err)
			}

			content := readTestScript(t, scriptPath)

			if i == 0 {
				expectedContent = content
			}
			require.Equal(t, expectedContent, content)

			for _, varName := range []string{"A", "B", "NEW", "EMPTY"} {
				value, err := impl.ReadVariableAsString(ctx, scriptPath, varName)
				require.NoError(t, err)

				if i == 0 {
					expectedValues[varName] = value
				}
				require.Equal(t, expectedValues[varName], value)
			}

			for _, varName := range []string{"A", "B", "NEW", "EMPTY", "INNER_ONLY", "MISSING"} {
				exists, err := impl.VariableExists(ctx, scriptPath, varName)
				require.NoError(t, err)

				if i == 0 {
					expectedExists[varName] = exists
				}
				require.Equal(t, expectedExists[varName], exists)
			}

			require.Equal(t, "changed", expectedValues["A"])
			require.Equal(t, "it's", expectedValues["B"])
			require.Equal(t, "second", expectedValues["NEW"])
			require.Equal(t, "", expectedValues["EMPTY"])

			require.True(t, expectedExists["A"])
			require.True(t, expectedExists["EMPTY"])
			require.False(t, expectedExists["INNER_ONLY"])
			require.False(t, expectedExists["MISSING"])
		})
	}
}
