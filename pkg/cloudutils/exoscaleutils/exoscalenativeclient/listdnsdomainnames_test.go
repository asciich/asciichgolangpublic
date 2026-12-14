package exoscalenativeclient_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/cloudutils/exoscaleutils/exoscalenativeclient"
	"github.com/asciich/asciichgolangpublic/pkg/continuousintegration"
)

func TestListDnsDomainNames(t *testing.T) {
	t.Run("returns alphabetically sorted names", func(t *testing.T) {
		continuousintegration.SkipInGithubCi(t, "No exoscale credentials available in Github.")
		ctx := getCtx()

		client, err := exoscalenativeclient.NewNativeClientFromEnvVars(ctx)
		require.NoError(t, err)

		domainNames, err := exoscalenativeclient.ListDnsDomainNames(ctx, client)
		require.NoError(t, err)

		// The output has to be sorted to be deterministic:
		require.True(t, sort.StringsAreSorted(domainNames))
	})
}
