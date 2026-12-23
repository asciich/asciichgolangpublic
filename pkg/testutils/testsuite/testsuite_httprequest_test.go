package testsuite_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testsuite"
)

func Test_LoadHttpRequestTestCases(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	loaded, err := testsuite.LoadFromBytes(ctx, []byte(`---
name: "HTTP request yaml"
test_cases:
  - name: "defaults"
    test_type: http_request
    url: https://example.com

  - name: "all fields"
    test_type: http_request
    url: https://example.com/admin
    method: post
    allowed_exit_codes:
      - 200
      - 401
`))
	require.NoError(t, err)

	suite, ok := loaded.(*testsuite.TestSuite)
	require.True(t, ok)
	require.Len(t, suite.TestCases, 2)

	t.Run("defaults", func(t *testing.T) {
		tc := suite.TestCases[0]

		url, err := tc.GetUrl()
		require.NoError(t, err)
		require.EqualValues(t, "https://example.com", url)

		method, err := tc.GetMethod()
		require.NoError(t, err)
		require.EqualValues(t, "GET", method)

		codes, err := tc.GetAllowedExitCodes()
		require.NoError(t, err)
		require.EqualValues(t, []int{200}, codes)
	})

	t.Run("all fields", func(t *testing.T) {
		tc := suite.TestCases[1]

		url, err := tc.GetUrl()
		require.NoError(t, err)
		require.EqualValues(t, "https://example.com/admin", url)

		method, err := tc.GetMethod()
		require.NoError(t, err)
		require.EqualValues(t, "POST", method)

		codes, err := tc.GetAllowedExitCodes()
		require.NoError(t, err)
		require.EqualValues(t, []int{200, 401}, codes)
	})
}
