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
	disableIPv6  bool
}

func (s *ipv6TestSource) GetHostName(ctx context.Context) (string, error) {
	return "ipv6testhost", nil
}

func (s *ipv6TestSource) GetNetworkInterfaces(ctx context.Context) ([]hostreconciler.NetworkInterface, error) {
	return []hostreconciler.NetworkInterface{}, nil
}

func (s *ipv6TestSource) GetDisableIPv6(ctx context.Context) (bool, error) {
	return s.disableIPv6, nil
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

func Test_DirectorySource_GetDisableIPv6(t *testing.T) {
	ctx := context.Background()

	t.Run("not configured defaults to false", func(t *testing.T) {
		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, "---\nhostname: host.example.com\n"))
		require.NoError(t, err)

		disableIPv6, err := source.GetDisableIPv6(ctx)
		require.NoError(t, err)
		require.False(t, disableIPv6)
	})

	t.Run("network section without disable_ipv6 defaults to false", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  interfaces:\n    - name: enp0\n      deactivate_offloading: true\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		disableIPv6, err := source.GetDisableIPv6(ctx)
		require.NoError(t, err)
		require.False(t, disableIPv6)
	})

	t.Run("disable_ipv6 true", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  disable_ipv6: true\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		disableIPv6, err := source.GetDisableIPv6(ctx)
		require.NoError(t, err)
		require.True(t, disableIPv6)
	})

	t.Run("disable_ipv6 false", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  disable_ipv6: false\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		disableIPv6, err := source.GetDisableIPv6(ctx)
		require.NoError(t, err)
		require.False(t, disableIPv6)
	})

	t.Run("disable_ipv6 together with interfaces", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  disable_ipv6: true\n  interfaces:\n    - name: enp0\n      layer2_bridge: br0\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		disableIPv6, err := source.GetDisableIPv6(ctx)
		require.NoError(t, err)
		require.True(t, disableIPv6)

		interfaces, err := source.GetNetworkInterfaces(ctx)
		require.NoError(t, err)
		require.Equal(t, []hostreconciler.NetworkInterface{{Name: "enp0", Layer2Bridge: "br0"}}, interfaces)
	})

	t.Run("non boolean value is rejected", func(t *testing.T) {
		content := "---\nhostname: host.example.com\nnetwork:\n  disable_ipv6: maybe\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		disableIPv6, err := source.GetDisableIPv6(ctx)
		require.Error(t, err)
		require.False(t, disableIPv6)
	})

	t.Run("disable_ipv6 on the top level is rejected", func(t *testing.T) {
		content := "---\nhostname: host.example.com\ndisable_ipv6: true\n"

		source, err := hostreconciler.NewDirectorySource(createConfigDir(t, content))
		require.NoError(t, err)

		_, err = source.GetDisableIPv6(ctx)
		require.Error(t, err)
	})

	t.Run("config dir does not exist", func(t *testing.T) {
		source, err := hostreconciler.NewDirectorySource(filepath.Join(t.TempDir(), "does-not-exist"))
		require.NoError(t, err)

		_, err = source.GetDisableIPv6(ctx)
		require.Error(t, err)
	})
}

func Test_ReconcileOnce_DisableIPv6(t *testing.T) {
	ctx := context.Background()

	t.Run("host is left untouched without root if IPv6 has to be disabled", func(t *testing.T) {
		isRoot, err := userutils.IsRunningAsRoot(ctx)
		require.NoError(t, err)

		if isRoot {
			t.Skip("Test validates behavior without root privileges but is running as root.")
		}

		markerPath := filepath.Join(t.TempDir(), "before_script_executed")

		source := &ipv6TestSource{
			beforeScript: []string{"touch '" + markerPath + "'"},
			disableIPv6:  true,
		}

		err = hostreconciler.ReconcileOnce(ctx, source, &hostreconcileroptions.RunOptions{})
		require.Error(t, err)
		require.Contains(t, err.Error(), "disable IPv6")

		exists, err := nativefiles.Exists(ctx, markerPath)
		require.NoError(t, err)
		require.False(t, exists, "before_script must not run if root privileges are missing.")
	})
}
