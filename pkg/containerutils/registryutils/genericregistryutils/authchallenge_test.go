package genericregistryutils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

const harborChallenge = `Bearer realm="https://harbor.k8sinfra.asciich.ch/service/token",service="harbor-registry",scope="repository:containerimages-public/a-helper:pull"`

func Test_ParseAuthChallenge(t *testing.T) {
	t.Run("harbor bearer challenge", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge(harborChallenge)
		require.NoError(t, err)
		require.EqualValues(t, "bearer", challenge.Scheme)
		require.EqualValues(t, "https://harbor.k8sinfra.asciich.ch/service/token", challenge.Params["realm"])
		require.EqualValues(t, "harbor-registry", challenge.Params["service"])
		require.EqualValues(t, "repository:containerimages-public/a-helper:pull", challenge.Params["scope"])
	})

	t.Run("scheme and keys are case-insensitive", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge(`BEARER Realm="https://example.com/token",SERVICE="svc"`)
		require.NoError(t, err)
		require.EqualValues(t, "bearer", challenge.Scheme)
		require.EqualValues(t, "https://example.com/token", challenge.Params["realm"])
		require.EqualValues(t, "svc", challenge.Params["service"])
	})

	t.Run("quoted value containing a comma", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge(`Bearer realm="https://example.com/token",scope="repository:app:pull,push",service="svc"`)
		require.NoError(t, err)
		require.EqualValues(t, "repository:app:pull,push", challenge.Params["scope"])
		require.EqualValues(t, "svc", challenge.Params["service"])
	})

	t.Run("escaped quote inside a quoted value", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge(`Bearer error_description="the \"token\" expired"`)
		require.NoError(t, err)
		require.EqualValues(t, `the "token" expired`, challenge.Params["error_description"])
	})

	t.Run("unquoted values and spaces after commas", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge(`Bearer realm="https://example.com/token", service=svc, scope=repository:app:pull`)
		require.NoError(t, err)
		require.EqualValues(t, "svc", challenge.Params["service"])
		require.EqualValues(t, "repository:app:pull", challenge.Params["scope"])
	})

	t.Run("basic challenge", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge(`Basic realm="Registry Realm"`)
		require.NoError(t, err)
		require.EqualValues(t, "basic", challenge.Scheme)
		require.EqualValues(t, "Registry Realm", challenge.Params["realm"])
	})

	t.Run("scheme without parameters", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge("Bearer")
		require.NoError(t, err)
		require.EqualValues(t, "bearer", challenge.Scheme)
		require.Empty(t, challenge.Params)
	})

	t.Run("empty header", func(t *testing.T) {
		_, err := genericregistryutils.ParseAuthChallenge("")
		require.Error(t, err)
	})

	t.Run("parameter without value", func(t *testing.T) {
		_, err := genericregistryutils.ParseAuthChallenge(`Bearer realm`)
		require.Error(t, err)
	})

	t.Run("quoted string not terminated", func(t *testing.T) {
		_, err := genericregistryutils.ParseAuthChallenge(`Bearer realm="https://example.com/token`)
		require.Error(t, err)
	})

	t.Run("multiple challenges are not supported", func(t *testing.T) {
		_, err := genericregistryutils.ParseAuthChallenge(`Basic realm="x", Bearer realm="https://example.com/token"`)
		require.Error(t, err)
	})
}

func Test_GetBearerTokenUrl(t *testing.T) {
	ctx := context.Background()

	t.Run("harbor challenge", func(t *testing.T) {
		challenge, err := genericregistryutils.ParseAuthChallenge(harborChallenge)
		require.NoError(t, err)

		tokenUrl, err := genericregistryutils.GetBearerTokenUrl(ctx, challenge)
		require.NoError(t, err)

		parsed, err := urlsutils.ParseUrl(ctx, tokenUrl, nil)
		require.NoError(t, err)
		require.EqualValues(t, "https", parsed.Scheme)
		require.EqualValues(t, "harbor.k8sinfra.asciich.ch", parsed.Host)
		require.EqualValues(t, "/service/token", parsed.Path)
		require.EqualValues(t, "harbor-registry", parsed.Query().Get("service"))
		require.EqualValues(t, "repository:containerimages-public/a-helper:pull", parsed.Query().Get("scope"))
	})

	t.Run("existing query of the realm is kept", func(t *testing.T) {
		tokenUrl, err := genericregistryutils.GetBearerTokenUrl(ctx, &genericregistryutils.AuthChallenge{
			Scheme: "bearer",
			Params: map[string]string{"realm": "https://example.com/token?account=anonymous", "service": "svc"},
		})
		require.NoError(t, err)

		parsed, err := urlsutils.ParseUrl(ctx, tokenUrl, nil)
		require.NoError(t, err)
		require.EqualValues(t, "anonymous", parsed.Query().Get("account"))
		require.EqualValues(t, "svc", parsed.Query().Get("service"))
		require.EqualValues(t, "", parsed.Query().Get("scope"))
	})

	t.Run("http realm is allowed", func(t *testing.T) {
		tokenUrl, err := genericregistryutils.GetBearerTokenUrl(ctx, &genericregistryutils.AuthChallenge{
			Scheme: "bearer",
			Params: map[string]string{"realm": "http://127.0.0.1:5001/token"},
		})
		require.NoError(t, err)
		require.Contains(t, tokenUrl, "http://127.0.0.1:5001/token")
	})

	t.Run("basic challenge", func(t *testing.T) {
		_, err := genericregistryutils.GetBearerTokenUrl(ctx, &genericregistryutils.AuthChallenge{
			Scheme: "basic",
			Params: map[string]string{"realm": "https://example.com/token"},
		})
		require.Error(t, err)
	})

	t.Run("missing realm", func(t *testing.T) {
		_, err := genericregistryutils.GetBearerTokenUrl(ctx, &genericregistryutils.AuthChallenge{Scheme: "bearer", Params: map[string]string{}})
		require.Error(t, err)
	})

	t.Run("realm is not a http url", func(t *testing.T) {
		_, err := genericregistryutils.GetBearerTokenUrl(ctx, &genericregistryutils.AuthChallenge{
			Scheme: "bearer",
			Params: map[string]string{"realm": "file:///etc/passwd"},
		})
		require.Error(t, err)
	})

	t.Run("nil challenge", func(t *testing.T) {
		_, err := genericregistryutils.GetBearerTokenUrl(ctx, nil)
		require.Error(t, err)
	})
}
