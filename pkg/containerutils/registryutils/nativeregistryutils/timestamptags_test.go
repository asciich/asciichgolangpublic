package nativeregistryutils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/nativeregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/testregistry"
)

// A repository like the "a-helper" image: Tags are timestamps and there is no "latest" tag.
func startTimestampTestRegistry() *testregistry.Registry {
	return testregistry.Start(
		"a-helper",
		map[string]string{
			"20261129_101500": `{"build":1}`,
			"20261130_232658": `{"build":2}`,
			"20261202_235959": `{"build":3}`,
			"20261203_230241": `{"build":4}`,
		},
		2,
	)
}

func Test_GetNewestVersionPinnedImageIdentifier_TimestampTagsWithoutLatest(t *testing.T) {
	ctx := context.Background()

	registry := startTimestampTestRegistry()
	defer registry.Close()

	host := registry.GetHostPort()

	t.Run("older timestamp tag returns the newest one", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/a-helper:20261130_232658")
		require.NoError(t, err)
		require.EqualValues(t, host+"/a-helper:20261203_230241", ret)
	})

	t.Run("no tag returns the newest one", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/a-helper")
		require.NoError(t, err)
		require.EqualValues(t, host+"/a-helper:20261203_230241", ret)
	})

	t.Run("latest returns the newest one", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/a-helper:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/a-helper:20261203_230241", ret)
	})

	t.Run("result is stable", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/a-helper:20261203_230241")
		require.NoError(t, err)
		require.EqualValues(t, host+"/a-helper:20261203_230241", ret)
	})

	t.Run("not existing named tag is an error", func(t *testing.T) {
		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/a-helper:noble")
		require.Error(t, err)
	})
}

func Test_GetNewestVersionPinnedImageIdentifier_TimestampTagsWithBearerToken(t *testing.T) {
	registry := startTimestampTestRegistry()
	defer registry.Close()
	registry.RequireBearerToken()

	host := registry.GetHostPort()

	ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(context.Background(), host+"/a-helper")
	require.NoError(t, err)
	require.EqualValues(t, host+"/a-helper:20261203_230241", ret)

	// The 404 of the not existing "latest" tag must not cause additional token requests.
	require.EqualValues(t, 1, registry.GetTokenRequestCount())
}

func Test_GetNewestVersionPinnedImageIdentifier_OnlyPrefixedTagsWithoutLatest(t *testing.T) {
	ctx := context.Background()

	registry := testregistry.Start(
		"app",
		map[string]string{
			"base-20261129.0.632636": `{"build":2}`,
			"base-20260419.0.517065": `{"build":1}`,
		},
		0,
	)
	defer registry.Close()

	host := registry.GetHostPort()

	t.Run("no tag is an error because there is no tag without prefix", func(t *testing.T) {
		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/app")
		require.Error(t, err)
		require.Contains(t, err.Error(), "prefix")
	})

	t.Run("a tag with prefix works without latest", func(t *testing.T) {
		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/app:base-20260419.0.517065")
		require.NoError(t, err)
		require.EqualValues(t, host+"/app:base-20261129.0.632636", ret)
	})
}
