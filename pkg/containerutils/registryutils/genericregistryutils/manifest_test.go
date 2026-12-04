package genericregistryutils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
)

func Test_ComputeManifestDigest(t *testing.T) {
	t.Run("known sha256", func(t *testing.T) {
		ret, err := genericregistryutils.ComputeManifestDigest([]byte("abc"))
		require.NoError(t, err)
		require.EqualValues(t, "sha256:ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad", ret)
	})

	t.Run("same content returns same digest", func(t *testing.T) {
		a, err := genericregistryutils.ComputeManifestDigest([]byte(`{"a":1}`))
		require.NoError(t, err)

		b, err := genericregistryutils.ComputeManifestDigest([]byte(`{"a":1}`))
		require.NoError(t, err)

		require.EqualValues(t, a, b)
	})

	t.Run("different content returns different digest", func(t *testing.T) {
		a, err := genericregistryutils.ComputeManifestDigest([]byte(`{"a":1}`))
		require.NoError(t, err)

		b, err := genericregistryutils.ComputeManifestDigest([]byte(`{"a":2}`))
		require.NoError(t, err)

		require.NotEqual(t, a, b)
	})

	t.Run("empty manifest", func(t *testing.T) {
		_, err := genericregistryutils.ComputeManifestDigest([]byte{})
		require.Error(t, err)
	})
}
