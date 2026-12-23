package testsuite_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testsuite"
)

func Test_LoadBashTestCases(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	loaded, err := testsuite.LoadFromBytes(ctx, []byte(`---
name: "Bash yaml"
test_cases:
  - name: "one-liner"
    test_type: bash
    command: echo hello | grep -q hello

  - name: "script"
    test_type: bash
    script: |
      set -e
      echo hello
`))
	require.NoError(t, err)

	suite, ok := loaded.(*testsuite.TestSuite)
	require.True(t, ok)
	require.Len(t, suite.TestCases, 2)

	t.Run("one-liner", func(t *testing.T) {
		script, err := suite.TestCases[0].GetBashScript()
		require.NoError(t, err)
		require.EqualValues(t, "echo hello | grep -q hello", script)
	})

	t.Run("script keeps its lines", func(t *testing.T) {
		script, err := suite.TestCases[1].GetBashScript()
		require.NoError(t, err)
		require.EqualValues(t, "set -e\necho hello\n", script)
	})
}
