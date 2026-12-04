package nativeregistryutils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/nativeregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/testregistry"
)

const (
	manifest2604 = `{"release":"26.04"}`
	manifest2510 = `{"release":"25.10"}`
	manifest2404 = `{"release":"24.04"}`
)

func Test_GetNewestVersionPinnedImageIdentifier_PrivateRegistry_Ubuntu(t *testing.T) {
	ubuntuManifests := map[string]string{
		"latest":         manifest2604,
		"26.04":          manifest2604,
		"noble":          manifest2604,
		"noble-20261101": manifest2604, // Higher number but has a prefix: Must not win.
		"25.10":          manifest2510,
		"24.04":          manifest2404,
	}

	// Page size 2 simulates a registry limiting the number of tags per page.
	registry := testregistry.Start("ubuntu", ubuntuManifests, 2)
	defer registry.Close()

	host := registry.GetHostPort()
	ctx := context.Background()

	t.Run("latest", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})

	t.Run("no tag", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})

	t.Run("older pinned tag returns the newest release", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:24.04")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})

	t.Run("result is stable", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:26.04")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})

	t.Run("named tag is resolved by its own digest", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:noble")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})

	t.Run("not existing repository", func(t *testing.T) {
		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/does-not-exist:latest")
		require.Error(t, err)
	})

	t.Run("not existing prefix", func(t *testing.T) {
		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:does-not-exist-20260101")
		require.Error(t, err)
	})
}

func Test_GetNewestVersionPinnedImageIdentifier_PrivateRegistry_Prefix(t *testing.T) {
	archManifests := map[string]string{
		"latest":                          `{"build":"newest"}`,
		"base":                            `{"build":"newest"}`,
		"base-20261129.0.632636":          `{"build":"newest"}`,
		"base-20261122.0.629543":          `{"build":"previous"}`,
		"base-20260419.0.517065":          `{"build":"old"}`,
		"base-devel-20261201.0.640000":    `{"build":"devel"}`,
		"multilib-devel-20261201.0.64001": `{"build":"multilib"}`,
	}

	registry := testregistry.Start("archlinux", archManifests, 0)
	defer registry.Close()

	host := registry.GetHostPort()
	ctx := context.Background()

	t.Run("prefix is preserved and the newest version returned", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/archlinux:base-20260419.0.517065")
		require.NoError(t, err)
		require.EqualValues(t, host+"/archlinux:base-20261129.0.632636", ret)
	})

	t.Run("other prefixes are not mixed in", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/archlinux:base-devel-20261201.0.640000")
		require.NoError(t, err)
		require.EqualValues(t, host+"/archlinux:base-devel-20261201.0.640000", ret)
	})

	t.Run("prefixed result is stable", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/archlinux:base-20261129.0.632636")
		require.NoError(t, err)
		require.EqualValues(t, host+"/archlinux:base-20261129.0.632636", ret)
	})

	t.Run("latest falls back to the prefixed tag with the same digest", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/archlinux:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/archlinux:base-20261129.0.632636", ret)
	})
}

func Test_GetNewestVersionPinnedImageIdentifier_PrivateRegistry_Errors(t *testing.T) {
	ctx := context.Background()

	t.Run("no version pinned tag with the digest of latest", func(t *testing.T) {
		registry := testregistry.Start(
			"app",
			map[string]string{
				"latest": `{"build":"unreleased"}`,
				"1.0":    `{"build":"released"}`,
			},
			0,
		)
		defer registry.Close()

		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, registry.GetHostPort()+"/app:latest")
		require.Error(t, err)
	})

	t.Run("latest does not exist: the newest version pinned tag without prefix is used", func(t *testing.T) {
		registry := testregistry.Start(
			"app",
			map[string]string{
				"1.0": `{"build":"released"}`,
				"1.1": `{"build":"released-later"}`,
			},
			0,
		)
		defer registry.Close()

		host := registry.GetHostPort()

		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/app:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/app:1.1", ret)
	})

	t.Run("latest does not exist and there is no version pinned tag", func(t *testing.T) {
		registry := testregistry.Start("app", map[string]string{"noble": `{"build":"released"}`}, 0)
		defer registry.Close()

		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, registry.GetHostPort()+"/app:latest")
		require.Error(t, err)
	})

	t.Run("no tags at all", func(t *testing.T) {
		registry := testregistry.Start("app", map[string]string{}, 0)
		defer registry.Close()

		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, registry.GetHostPort()+"/app:latest")
		require.Error(t, err)
	})

	t.Run("empty image name", func(t *testing.T) {
		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, "")
		require.Error(t, err)
	})
}
