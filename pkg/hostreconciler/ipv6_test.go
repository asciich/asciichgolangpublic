package hostreconciler_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/hostreconciler"
	"github.com/asciich/asciichgolangpublic/pkg/hostreconciler/hostreconcileroptions"
	"github.com/asciich/asciichgolangpublic/pkg/userutils"
)

// ipv6TestSource is a minimal Source used to test the IPv6 reconciliation.
type ipv6TestSource struct {
	beforeScript []string
	ipv6Enabled  *bool
}

func (s *ipv6TestSource) GetHostName(ctx context.Context) (string, error) {
	return "ipv6testhost", nil
}

func (s *ipv6TestSource) GetNetworkInterfaces(ctx context.Context) ([]hostreconciler.NetworkInterface, error) {
	return []hostreconciler.NetworkInterface{}, nil
}

func (s *ipv6TestSource) GetIPv6Enabled(ctx context.Context) (*bool, error) {
	return s.ipv6Enabled, nil
}

func (s *ipv6TestSource) GetBeforeScript(ctx context.Context) ([]string, error) {
	return s.beforeScript, nil
}

func (s *ipv6TestSource) GetDockerComposeProjects(ctx context.Context) ([]hostreconciler.DockerComposeProject, error) {
	return []hostreconciler.DockerComposeProject{}, nil
}

func (s *ipv6TestSource) GetKVMConfig(ctx context.Context) (*hostreconciler.KVMConfig, error) {
	return &hostreconciler.KVMConfig{}, nil
}

func (s *ipv6TestSource) GetPackagesConfig(ctx context.Context) (*hostreconciler.PackagesConfig, error) {
	return &hostreconciler.PackagesConfig{}, nil
}

func boolPtr(value bool) *bool {
	return &value
}

func Test_DirectorySource_GetIPv6Enabled(t *testing.T) {
	ctx := context.Background()

	t.Run("not configured returns nil", func(t *testing.T) {
		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, "---\nhostname: host.example.com\n"))
		require.NoError(t, err)

		ipv6Enabled, err := source.GetIPv6Enabled(ctx)
		require.NoError(t, err)
		require.Nil(t, ipv6Enabled)
	})

	t.Run("network section without ipv6_enabled returns nil", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  interfaces:\n    - name: enp0\n      deactivate_offloading: true\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		ipv6Enabled, err := source.GetIPv6Enabled(ctx)
		require.NoError(t, err)
		require.Nil(t, ipv6Enabled)
	})

	t.Run("ipv6_enabled true", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  ipv6_enabled: true\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		ipv6Enabled, err := source.GetIPv6Enabled(ctx)
		require.NoError(t, err)
		require.NotNil(t, ipv6Enabled)
		require.True(t, *ipv6Enabled)
	})

	t.Run("ipv6_enabled false is distinguishable from not configured", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  ipv6_enabled: false\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		ipv6Enabled, err := source.GetIPv6Enabled(ctx)
		require.NoError(t, err)
		require.NotNil(t, ipv6Enabled)
		require.False(t, *ipv6Enabled)
	})

	t.Run("ipv6_enabled together with interfaces", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  ipv6_enabled: false\n  interfaces:\n    - name: enp0\n      layer2_bridge: br0\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		ipv6Enabled, err := source.GetIPv6Enabled(ctx)
		require.NoError(t, err)
		require.NotNil(t, ipv6Enabled)
		require.False(t, *ipv6Enabled)

		interfaces, err := source.GetNetworkInterfaces(ctx)
		require.NoError(t, err)
		require.Equal(t, []hostreconciler.NetworkInterface{{Name: "enp0", Layer2Bridge: "br0"}}, interfaces)
	})

	t.Run("non boolean value is rejected", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  ipv6_enabled: maybe\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		ipv6Enabled, err := source.GetIPv6Enabled(ctx)
		require.Error(t, err)
		require.Nil(t, ipv6Enabled)
	})

	t.Run("old name disable_ipv6 is rejected", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  disable_ipv6: true\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		_, err = source.GetIPv6Enabled(ctx)
		require.Error(t, err)
	})

	t.Run("ipv6_enabled on the top level is rejected", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nipv6_enabled: true\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		_, err = source.GetIPv6Enabled(ctx)
		require.Error(t, err)
	})

	t.Run("config dir does not exist", func(t *testing.T) {
		source, err := hostreconciler.NewDirectorySource(filepath.Join(t.TempDir(), "does-not-exist"))
		require.NoError(t, err)

		_, err = source.GetIPv6Enabled(ctx)
		require.Error(t, err)
	})
}

func Test_ReconcileOnce_IPv6Enabled(t *testing.T) {
	ctx := context.Background()

	for _, tt := range []struct {
		name        string
		ipv6Enabled bool
	}{
		{"enable", true},
		{"disable", false},
	} {
		t.Run("host is left untouched without root if IPv6 has to be set: "+tt.name, func(t *testing.T) {
			isRoot, err := userutils.IsRunningAsRoot(ctx)
			require.NoError(t, err)

			if isRoot {
				t.Skip("Test validates behavior without root privileges but is running as root.")
			}

			markerPath := filepath.Join(t.TempDir(), "before_script_executed")

			source := &ipv6TestSource{
				beforeScript: []string{"touch '" + markerPath + "'"},
				ipv6Enabled:  boolPtr(tt.ipv6Enabled),
			}

			err = hostreconciler.ReconcileOnce(ctx, source, &hostreconcileroptions.RunOptions{})
			require.Error(t, err)
			require.Contains(t, err.Error(), "IPv6")

			exists, err := nativefiles.Exists(ctx, markerPath)
			require.NoError(t, err)
			require.False(t, exists, "before_script must not run if root privileges are missing.")
		})
	}
}
