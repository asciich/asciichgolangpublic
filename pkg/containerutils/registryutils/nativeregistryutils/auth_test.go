package nativeregistryutils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/nativeregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/testregistry"
)

func startAuthTestRegistry() *testregistry.Registry {
	return testregistry.Start(
		"ubuntu",
		map[string]string{
			"latest":                 `{"release":"new"}`,
			"26.04":                  `{"release":"new"}`,
			"24.04":                  `{"release":"old"}`,
			"base-20261129.0.632636": `{"release":"base-new"}`,
			"base-20260419.0.517065": `{"release":"base-old"}`,
		},
		2, // Small pages: the token must be reused for all page requests.
	)
}

func Test_GetNewestVersionPinnedImageIdentifier_AnonymousBearerToken(t *testing.T) {
	ctx := context.Background()

	t.Run("latest is resolved after the token handshake", func(t *testing.T) {
		registry := startAuthTestRegistry()
		defer registry.Close()
		registry.RequireBearerToken()

		host := registry.GetHostPort()

		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})

	t.Run("one token is used for the whole lookup", func(t *testing.T) {
		registry := startAuthTestRegistry()
		defer registry.Close()
		registry.RequireBearerToken()

		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, registry.GetHostPort()+"/ubuntu:latest")
		require.NoError(t, err)

		// Many requests (manifests and tag list pages) but only one token request.
		require.EqualValues(t, 1, registry.GetTokenRequestCount())
	})

	t.Run("prefixed tag is resolved after the token handshake", func(t *testing.T) {
		registry := startAuthTestRegistry()
		defer registry.Close()
		registry.RequireBearerToken()

		host := registry.GetHostPort()

		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:base-20260419.0.517065")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:base-20261129.0.632636", ret)
		require.EqualValues(t, 1, registry.GetTokenRequestCount())
	})

	t.Run("registry without authentication needs no token", func(t *testing.T) {
		registry := startAuthTestRegistry()
		defer registry.Close()

		host := registry.GetHostPort()

		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, host+"/ubuntu:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
		require.EqualValues(t, 0, registry.GetTokenRequestCount())
	})

	t.Run("repository requiring credentials returns a clear error", func(t *testing.T) {
		registry := startAuthTestRegistry()
		defer registry.Close()
		registry.RequireBearerToken()
		registry.DenyTokenRequests()

		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, registry.GetHostPort()+"/ubuntu:latest")
		require.Error(t, err)
		require.Contains(t, err.Error(), "credentials")
	})

	t.Run("basic authentication is not supported", func(t *testing.T) {
		registry := startAuthTestRegistry()
		defer registry.Close()
		registry.RequireBasicAuth()

		_, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(ctx, registry.GetHostPort()+"/ubuntu:latest")
		require.Error(t, err)
		require.Contains(t, err.Error(), "basic")
	})
}
