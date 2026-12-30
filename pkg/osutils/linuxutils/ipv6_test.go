package linuxutils_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/commandexecutorfile"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils/commandexecutorlinuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils/genericlinuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/linuxutils/nativelinuxutils"
	"github.com/asciich/asciichgolangpublic/pkg/osutils/osutilsoption"
	"github.com/asciich/asciichgolangpublic/pkg/userutils"
)

// Environment variable which has to be set to '1' to run the tests which really change the IPv6 configuration of the machine running the tests.
const ipV6ChangeTestEnvName = "ASCIICHGOLANGPUBLIC_TEST_CHANGE_IPV6"

type ipV6Implementation struct {
	Name          string
	DisableIpV6   func(ctx context.Context, options *osutilsoption.DisableIpV6Options) error
	EnableIpV6    func(ctx context.Context, options *osutilsoption.EnableIpV6Options) error
	IsIpV6Enabled func(ctx context.Context) (bool, error)
}

func getIpV6Implementations() []ipV6Implementation {
	exec := commandexecutorexecoo.Exec()

	return []ipV6Implementation{
		{
			Name:          "linuxutils",
			DisableIpV6:   linuxutils.DisableIpV6,
			EnableIpV6:    linuxutils.EnableIpV6,
			IsIpV6Enabled: linuxutils.IsIpV6Enabled,
		},
		{
			Name:          "native",
			DisableIpV6:   nativelinuxutils.DisableIpV6,
			EnableIpV6:    nativelinuxutils.EnableIpV6,
			IsIpV6Enabled: nativelinuxutils.IsIpV6Enabled,
		},
		{
			Name: "commandexecutor_exec",
			DisableIpV6: func(ctx context.Context, options *osutilsoption.DisableIpV6Options) error {
				return commandexecutorlinuxutils.DisableIpV6(ctx, exec, options)
			},
			EnableIpV6: func(ctx context.Context, options *osutilsoption.EnableIpV6Options) error {
				return commandexecutorlinuxutils.EnableIpV6(ctx, exec, options)
			},
			IsIpV6Enabled: func(ctx context.Context) (bool, error) {
				return commandexecutorlinuxutils.IsIpV6Enabled(ctx, exec)
			},
		},
	}
}

func Test_IsIpV6Enabled_allImplementationsReturnTheSameResult(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	expected, err := nativelinuxutils.IsIpV6Enabled(ctx)
	require.NoError(t, err)

	for _, impl := range getIpV6Implementations() {
		t.Run(impl.Name+"_returns the same result as native", func(t *testing.T) {
			enabled, err := impl.IsIpV6Enabled(ctx)
			require.NoError(t, err)
			require.EqualValues(t, expected, enabled)
		})
	}
}

func Test_DisableIpV6_nilOptionsReturnsError(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	for _, impl := range getIpV6Implementations() {
		t.Run(impl.Name+"_nil options", func(t *testing.T) {
			err := impl.DisableIpV6(ctx, nil)
			require.Error(t, err)
		})
	}
}

func Test_EnableIpV6_nilOptionsReturnsError(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	for _, impl := range getIpV6Implementations() {
		t.Run(impl.Name+"_nil options", func(t *testing.T) {
			err := impl.EnableIpV6(ctx, nil)
			require.Error(t, err)
		})
	}
}

func Test_DisableIpV6_requiresRoot(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	require.NoError(t, err)

	if isRoot {
		t.Skip("Running as root: the 'requires root' behavior can not be tested.")
	}

	for _, impl := range getIpV6Implementations() {
		t.Run(impl.Name+"_returns an error without root", func(t *testing.T) {
			err := impl.DisableIpV6(ctx, &osutilsoption.DisableIpV6Options{})
			require.Error(t, err)
		})
	}
}

func Test_EnableIpV6_requiresRoot(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	require.NoError(t, err)

	if isRoot {
		t.Skip("Running as root: the 'requires root' behavior can not be tested.")
	}

	for _, impl := range getIpV6Implementations() {
		t.Run(impl.Name+"_returns an error without root", func(t *testing.T) {
			err := impl.EnableIpV6(ctx, &osutilsoption.EnableIpV6Options{})
			require.Error(t, err)
		})
	}
}

// This test really disables and enables IPv6 on the machine running the tests.
// It is only executed if the environment variable ASCIICHGOLANGPUBLIC_TEST_CHANGE_IPV6=1 is set and the tests run as root.
func Test_DisableAndEnableIpV6_changesTheSystem(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	if os.Getenv(ipV6ChangeTestEnvName) != "1" {
		t.Skipf("Set %s=1 to run tests which change the IPv6 configuration.", ipV6ChangeTestEnvName)
	}

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	require.NoError(t, err)

	if !isRoot {
		t.Skip("Root privileges required.")
	}

	initiallyEnabled, err := linuxutils.IsIpV6Enabled(ctx)
	require.NoError(t, err)

	if !initiallyEnabled {
		t.Skip("IPv6 is not enabled on this machine. Nothing to disable.")
	}

	exec := commandexecutorexecoo.Exec()

	restore := func() {
		for _, key := range []string{genericlinuxutils.IpV6DisableAllSysctlKey, genericlinuxutils.IpV6DisableDefaultSysctlKey} {
			err := linuxutils.SetSysctlValue(ctx, exec, key, "0")
			require.NoError(t, err)
		}

		err := commandexecutorfile.Delete(ctx, exec, genericlinuxutils.IpV6SysctlFilePath, &filesoptions.DeleteOptions{})
		require.NoError(t, err)
	}

	defer restore()

	for _, impl := range getIpV6Implementations() {
		for _, persistent := range []bool{false, true} {
			name := impl.Name + "_runtime only"
			if persistent {
				name = impl.Name + "_persistent"
			}

			t.Run(name, func(t *testing.T) {
				restore()

				enabled, err := impl.IsIpV6Enabled(ctx)
				require.NoError(t, err)
				require.True(t, enabled)

				// Idempotent: the second call must not fail.
				for range 2 {
					err = impl.DisableIpV6(ctx, &osutilsoption.DisableIpV6Options{Persistent: persistent})
					require.NoError(t, err)

					enabled, err = impl.IsIpV6Enabled(ctx)
					require.NoError(t, err)
					require.False(t, enabled)
				}

				content, err := os.ReadFile(genericlinuxutils.IpV6SysctlFilePath)
				if persistent {
					require.NoError(t, err)
					require.EqualValues(t, genericlinuxutils.GetIpV6SysctlFileContent(), string(content))
				} else {
					require.ErrorIs(t, err, os.ErrNotExist)
				}

				// Enable again. Idempotent as well:
				for range 2 {
					err = impl.EnableIpV6(ctx, &osutilsoption.EnableIpV6Options{Persistent: persistent})
					require.NoError(t, err)

					enabled, err = impl.IsIpV6Enabled(ctx)
					require.NoError(t, err)
					require.True(t, enabled)
				}

				// The persistent disable file is gone, so IPv6 also stays enabled after a reboot:
				_, err = os.Stat(genericlinuxutils.IpV6SysctlFilePath)
				require.ErrorIs(t, err, os.ErrNotExist)
			})
		}
	}
}
