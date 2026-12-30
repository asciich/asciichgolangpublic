package genericlinuxutils_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils/genericlinuxutils"
)

func Test_IsIpV6EnabledByProcValue(t *testing.T) {
	t.Run("0 means enabled", func(t *testing.T) {
		enabled, err := genericlinuxutils.IsIpV6EnabledByProcValue("0\n")
		require.NoError(t, err)
		require.True(t, enabled)
	})

	t.Run("1 means disabled", func(t *testing.T) {
		enabled, err := genericlinuxutils.IsIpV6EnabledByProcValue("1\n")
		require.NoError(t, err)
		require.False(t, enabled)
	})

	t.Run("missing proc file means disabled", func(t *testing.T) {
		enabled, err := genericlinuxutils.IsIpV6EnabledByProcValue(genericlinuxutils.IpV6ProcFileMissing + "\n")
		require.NoError(t, err)
		require.False(t, enabled)
	})

	t.Run("empty value is an error", func(t *testing.T) {
		_, err := genericlinuxutils.IsIpV6EnabledByProcValue("")
		require.Error(t, err)
	})

	t.Run("unexpected value is an error", func(t *testing.T) {
		_, err := genericlinuxutils.IsIpV6EnabledByProcValue("2")
		require.Error(t, err)
	})
}

func Test_GetIpV6SysctlFileContent(t *testing.T) {
	t.Run("contains both keys", func(t *testing.T) {
		content := genericlinuxutils.GetIpV6SysctlFileContent()
		require.Contains(t, content, "net.ipv6.conf.all.disable_ipv6 = 1")
		require.Contains(t, content, "net.ipv6.conf.default.disable_ipv6 = 1")
	})

	t.Run("ends with a newline", func(t *testing.T) {
		require.True(t, strings.HasSuffix(genericlinuxutils.GetIpV6SysctlFileContent(), "\n"))
	})
}
