package nativeregistryutils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/nativeregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/testregistry"
)

func Test_GetNewestVersionPinnedImageIdentifier_DigestHeader(t *testing.T) {
	manifests := map[string]string{
		"latest": `{"release":"new"}`,
		"26.04":  `{"release":"new"}`,
		"24.04":  `{"release":"old"}`,
	}

	t.Run("registry sending the Docker-Content-Digest header", func(t *testing.T) {
		registry := testregistry.Start("ubuntu", manifests, 0)
		defer registry.Close()

		host := registry.GetHostPort()

		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(context.Background(), host+"/ubuntu:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})

	t.Run("registry not sending the Docker-Content-Digest header", func(t *testing.T) {
		registry := testregistry.Start("ubuntu", manifests, 0)
		defer registry.Close()
		registry.OmitDigestHeader()

		host := registry.GetHostPort()

		ret, err := nativeregistryutils.GetNewestVersionPinnedImageIdentifier(context.Background(), host+"/ubuntu:latest")
		require.NoError(t, err)
		require.EqualValues(t, host+"/ubuntu:26.04", ret)
	})
}
