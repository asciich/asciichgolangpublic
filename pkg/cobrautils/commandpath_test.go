package cobrautils_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/cobrautils"
)

// newTestRootCmd creates the command tree used by the tests:
//
//	mytool
//	└── files
//	    └── mkdir (alias: md)
//
// The root command has the persistent boolean flag '--verbose'.
// The returned pointer is set to true if the Run function of 'mkdir' is executed.
func newTestRootCmd() (*cobra.Command, *bool) {
	executed := false

	mkdirCmd := &cobra.Command{
		Use:     "mkdir <path>",
		Aliases: []string{"md"},
		Run: func(cmd *cobra.Command, args []string) {
			executed = true
		},
	}
	mkdirCmd.Flags().String("password", "", "A flag whose value must never end up in the command path.")

	filesCmd := &cobra.Command{
		Use: "files",
	}
	filesCmd.AddCommand(mkdirCmd)

	rootCmd := &cobra.Command{
		Use: "mytool [command]",
	}
	rootCmd.PersistentFlags().Bool("verbose", false, "Verbose output.")
	rootCmd.AddCommand(filesCmd)

	return rootCmd, &executed
}

func Test_GetCommandPath(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		expected string
	}{
		{"nil arguments return the root command", nil, "mytool"},
		{"empty arguments return the root command", []string{}, "mytool"},
		{"only a registered flag returns the root command", []string{"--verbose"}, "mytool"},
		{"subcommand", []string{"files"}, "mytool files"},
		{"nested subcommand", []string{"files", "mkdir"}, "mytool files mkdir"},
		{"positional arguments are not part of the path", []string{"files", "mkdir", "/tmp/a", "/tmp/b"}, "mytool files mkdir"},
		{"flag value as separate argument is not part of the path", []string{"files", "mkdir", "/tmp/a", "--password", "secret"}, "mytool files mkdir"},
		{"flag value with equals sign is not part of the path", []string{"files", "mkdir", "--password=secret", "/tmp/a"}, "mytool files mkdir"},
		{"registered boolean flag in front of the command", []string{"--verbose", "files", "mkdir"}, "mytool files mkdir"},
		{"alias resolves to the real command name", []string{"files", "md"}, "mytool files mkdir"},
		{"unknown command at the root returns the root command", []string{"unknown"}, "mytool"},
		{"unknown command followed by a known one returns the root command", []string{"unknown", "files"}, "mytool"},
		{"unknown command below a subcommand returns the subcommand", []string{"files", "unknown"}, "mytool files"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rootCmd, _ := newTestRootCmd()

			require.Equal(t, tt.expected, cobrautils.GetCommandPath(rootCmd, tt.args))
		})
	}
}

func Test_GetCommandPath_UsesNameAndNotTheUsageLine(t *testing.T) {
	t.Run("usage arguments of the root and subcommand are not part of the path", func(t *testing.T) {
		rootCmd, _ := newTestRootCmd()

		path := cobrautils.GetCommandPath(rootCmd, []string{"files", "mkdir"})

		require.Equal(t, "mytool files mkdir", path)
		require.NotContains(t, path, "[command]")
		require.NotContains(t, path, "<path>")
	})
}

func Test_GetCommandPath_DoesNotExecuteCommands(t *testing.T) {
	t.Run("the resolved command is not run", func(t *testing.T) {
		rootCmd, executed := newTestRootCmd()

		path := cobrautils.GetCommandPath(rootCmd, []string{"files", "mkdir", "/tmp/a"})

		require.Equal(t, "mytool files mkdir", path)
		require.False(t, *executed, "GetCommandPath must only resolve the command and never execute it")
	})
}

func Test_GetCommandPath_NoSecretsInPath(t *testing.T) {
	t.Run("neither positional arguments nor flag values are part of the path", func(t *testing.T) {
		rootCmd, _ := newTestRootCmd()

		path := cobrautils.GetCommandPath(rootCmd, []string{"files", "mkdir", "/tmp/top-secret-dir", "--password", "hunter2"})

		require.NotContains(t, path, "top-secret-dir")
		require.NotContains(t, path, "hunter2")
		require.NotContains(t, path, "password")
	})
}

func Test_GetCommandPath_RootWithoutSubcommands(t *testing.T) {
	t.Run("arguments of a root command without subcommands are not part of the path", func(t *testing.T) {
		rootCmd := &cobra.Command{Use: "single"}

		require.Equal(t, "single", cobrautils.GetCommandPath(rootCmd, []string{"a", "b"}))
	})
}
