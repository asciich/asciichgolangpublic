package testcase_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testcase"
)

func TestGetUrl(t *testing.T) {
	t.Run("returns url", func(t *testing.T) {
		tc := &testcase.TestCase{Url: "https://example.com/page"}
		url, err := tc.GetUrl()
		require.NoError(t, err)
		require.EqualValues(t, "https://example.com/page", url)
	})

	t.Run("error when empty", func(t *testing.T) {
		tc := &testcase.TestCase{}
		_, err := tc.GetUrl()
		require.Error(t, err)
		require.Contains(t, err.Error(), "url not set")
	})
}

func TestGetMethod(t *testing.T) {
	t.Run("defaults to GET", func(t *testing.T) {
		tc := &testcase.TestCase{}
		method, err := tc.GetMethod()
		require.NoError(t, err)
		require.EqualValues(t, "GET", method)
	})

	t.Run("is case insensitive", func(t *testing.T) {
		for _, toTest := range []string{"get", "Get", "GET", "GeT"} {
			tc := &testcase.TestCase{Method: toTest}
			method, err := tc.GetMethod()
			require.NoError(t, err)
			require.EqualValues(t, "GET", method)
		}
	})

	t.Run("other method", func(t *testing.T) {
		tc := &testcase.TestCase{Method: "post"}
		method, err := tc.GetMethod()
		require.NoError(t, err)
		require.EqualValues(t, "POST", method)
	})

	t.Run("whitespace only defaults to GET", func(t *testing.T) {
		tc := &testcase.TestCase{Method: "  "}
		method, err := tc.GetMethod()
		require.NoError(t, err)
		require.EqualValues(t, "GET", method)
	})

	t.Run("error when containing whitespace", func(t *testing.T) {
		tc := &testcase.TestCase{Method: "G ET"}
		_, err := tc.GetMethod()
		require.Error(t, err)
	})
}

func TestGetAllowedExitCodes(t *testing.T) {
	t.Run("defaults to 200", func(t *testing.T) {
		tc := &testcase.TestCase{}
		codes, err := tc.GetAllowedExitCodes()
		require.NoError(t, err)
		require.EqualValues(t, []int{200}, codes)
	})

	t.Run("returns the configured codes", func(t *testing.T) {
		tc := &testcase.TestCase{AllowedExitCodes: []int{200, 401, 404}}
		codes, err := tc.GetAllowedExitCodes()
		require.NoError(t, err)
		require.EqualValues(t, []int{200, 401, 404}, codes)
	})

	t.Run("returns a copy", func(t *testing.T) {
		tc := &testcase.TestCase{AllowedExitCodes: []int{200, 401}}
		codes, err := tc.GetAllowedExitCodes()
		require.NoError(t, err)

		codes[0] = 500
		require.EqualValues(t, []int{200, 401}, tc.AllowedExitCodes)
	})

	t.Run("error when below 100", func(t *testing.T) {
		tc := &testcase.TestCase{AllowedExitCodes: []int{99}}
		_, err := tc.GetAllowedExitCodes()
		require.Error(t, err)
	})

	t.Run("error when above 599", func(t *testing.T) {
		tc := &testcase.TestCase{AllowedExitCodes: []int{200, 600}}
		_, err := tc.GetAllowedExitCodes()
		require.Error(t, err)
	})
}
