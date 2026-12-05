package terminalutils_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/asciich/asciichgolangpublic/pkg/terminalutils"
)

// replaceStdin replaces os.Stdin by the given file and returns a function restoring the original os.Stdin.
//
// Usage: defer replaceStdin(file)()
func replaceStdin(file *os.File) func() {
	original := os.Stdin
	os.Stdin = file

	return func() {
		os.Stdin = original
	}
}

func Test_IsInteractive(t *testing.T) {
	t.Run("pipe is not interactive", func(t *testing.T) {
		reader, writer, err := os.Pipe()
		require.NoError(t, err)
		defer reader.Close()
		defer writer.Close()

		defer replaceStdin(reader)()

		interactive, err := terminalutils.IsInteractive()
		require.NoError(t, err)
		require.False(t, interactive)
	})

	t.Run("dev null is not interactive", func(t *testing.T) {
		devNull, err := os.Open(os.DevNull)
		require.NoError(t, err)
		defer devNull.Close()

		defer replaceStdin(devNull)()

		interactive, err := terminalutils.IsInteractive()
		require.NoError(t, err)
		require.False(t, interactive)
	})

	t.Run("redirected regular file is not interactive", func(t *testing.T) {
		// The test file itself is always available as a regular file in the working directory of the test.
		file, err := os.Open("isinteractive_test.go")
		require.NoError(t, err)
		defer file.Close()

		defer replaceStdin(file)()

		interactive, err := terminalutils.IsInteractive()
		require.NoError(t, err)
		require.False(t, interactive)
	})

	t.Run("closed stdin returns an error", func(t *testing.T) {
		reader, writer, err := os.Pipe()
		require.NoError(t, err)
		defer writer.Close()

		defer replaceStdin(reader)()

		require.NoError(t, reader.Close())

		interactive, err := terminalutils.IsInteractive()
		require.Error(t, err)
		require.False(t, interactive)
	})

	t.Run("nil stdin returns an error", func(t *testing.T) {
		defer replaceStdin(nil)()

		interactive, err := terminalutils.IsInteractive()
		require.Error(t, err)
		require.False(t, interactive)
	})
}
