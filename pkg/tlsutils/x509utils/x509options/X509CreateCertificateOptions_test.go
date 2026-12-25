package x509options_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/tlsutils/x509utils/x509options"
)

func getCtx() context.Context {
	return contextutils.ContextVerbose()
}

func TestX509CreateCertificateOptions_GetDeepCopy(t *testing.T) {
	t.Run("nil fields", func(t *testing.T) {
		original := x509options.NewX509CreateCertificateOptions()
		copy := original.GetDeepCopy()

		require.NotNil(t, copy)

		copy.UseTemporaryDirectory = true
		copy.CommonName = "modified.example.com"
		copy.CountryName = "CH"
		copy.Organization = "modified"
		copy.Locality = "modified"
		copy.SerialNumber = "42"
		copy.PrivateKeySize = 1024
		copy.KeyOutputFilePath = "/modified/key.pem"
		copy.CertificateOutputFilePath = "/modified/cert.pem"

		// Original should be unchanged.
		require.False(t, original.UseTemporaryDirectory)
		require.EqualValues(t, "", original.CommonName)
		require.EqualValues(t, "", original.CountryName)
		require.EqualValues(t, "", original.Organization)
		require.EqualValues(t, "", original.Locality)
		require.EqualValues(t, "", original.SerialNumber)
		require.EqualValues(t, 0, original.PrivateKeySize)
		require.EqualValues(t, "", original.KeyOutputFilePath)
		require.EqualValues(t, "", original.CertificateOutputFilePath)
	})

	t.Run("AdditionalSans slice is deep copied", func(t *testing.T) {
		original := x509options.NewX509CreateCertificateOptions()
		original.AdditionalSans = []string{"a.example.com", "b.example.com"}

		copy := original.GetDeepCopy()

		require.Equal(t, original.AdditionalSans, copy.AdditionalSans)

		copy.AdditionalSans[0] = "modified.example.com"
		copy.AdditionalSans = append(copy.AdditionalSans, "extra.example.com")

		// Original should be unchanged: slice must not be shared between copy and original.
		require.Equal(t, []string{"a.example.com", "b.example.com"}, original.AdditionalSans)
		require.Equal(t, []string{"modified.example.com", "b.example.com", "extra.example.com"}, copy.AdditionalSans)
	})

	t.Run("AdditionalSans nil stays nil", func(t *testing.T) {
		original := x509options.NewX509CreateCertificateOptions()

		copy := original.GetDeepCopy()

		require.Nil(t, original.AdditionalSans)
		require.Nil(t, copy.AdditionalSans)
	})
}

func Test_CreateCertOptions_GetValidityDuration(t *testing.T) {
	t.Run("default duration", func(t *testing.T) {
		options := &x509options.X509CreateCertificateOptions{}
		duration, err := options.GetValidityDurationAsString()
		require.NoError(t, err)
		require.EqualValues(t, "1months15d", duration)
	})
}

func Test_GetPrivateKeySizeOrDefaultIfUnset(t *testing.T) {
	ctx := getCtx()
	t.Run("key size unset", func(t *testing.T) {
		options := &x509options.X509CreateCertificateOptions{}
		require.EqualValues(t, 4096, options.GetPrivateKeySizeOrDefaultIfUnset(ctx))
	})

	t.Run("key size set to 1024", func(t *testing.T) {
		options := &x509options.X509CreateCertificateOptions{
			PrivateKeySize: 1024,
		}
		require.EqualValues(t, 1024, options.GetPrivateKeySizeOrDefaultIfUnset(ctx))
	})

	t.Run("key size set to 4096", func(t *testing.T) {
		options := &x509options.X509CreateCertificateOptions{
			PrivateKeySize: 4096,
		}
		require.EqualValues(t, 4096, options.GetPrivateKeySizeOrDefaultIfUnset(ctx))
	})
}
