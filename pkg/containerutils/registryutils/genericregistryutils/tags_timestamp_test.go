package genericregistryutils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
)

func Test_TimestampTags_Parse(t *testing.T) {
	t.Run("timestamp tag is version pinned without prefix", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("20261130_232658")
		require.True(t, ok)
		require.EqualValues(t, "", prefix)
		require.EqualValues(t, "20261130_232658", version)
	})

	t.Run("prefix and timestamp", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("nightly-20261130_232658")
		require.True(t, ok)
		require.EqualValues(t, "nightly-", prefix)
		require.EqualValues(t, "20261130_232658", version)
	})

	t.Run("underscore in the prefix", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("build_20261130")
		require.True(t, ok)
		require.EqualValues(t, "build_", prefix)
		require.EqualValues(t, "20261130", version)
	})

	t.Run("timestamp tag is resolved by latest", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("20261130_232658")
		require.NoError(t, err)
		require.EqualValues(t, "latest", ret)
	})
}

func Test_TimestampTags_CompareVersions(t *testing.T) {
	t.Run("newer day", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("20261203_230241", "20261130_232658"), 0)
		require.Less(t, genericregistryutils.CompareVersions("20261130_232658", "20261203_230241"), 0)
	})

	t.Run("day wins over time of day", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("20261203_010101", "20261202_235959"), 0)
	})

	t.Run("same day newer time", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("20261130_232659", "20261130_232658"), 0)
	})

	t.Run("equal", func(t *testing.T) {
		require.EqualValues(t, 0, genericregistryutils.CompareVersions("20261130_232658", "20261130_232658"))
	})
}

func Test_TimestampTags_Find(t *testing.T) {
	tags := []string{
		"20261129_101500",
		"20261130_232658",
		"20261203_230241",
		"20261202_235959",
		"noble",
	}

	t.Run("newest tag without prefix", func(t *testing.T) {
		ret, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(tags, "")
		require.NoError(t, err)
		require.EqualValues(t, "20261203_230241", ret)
	})

	t.Run("sorted newest first", func(t *testing.T) {
		ret := genericregistryutils.SortVersionPinnedTagsPreferredFirst(tags)
		require.EqualValues(
			t,
			[]string{"20261203_230241", "20261202_235959", "20261130_232658", "20261129_101500"},
			ret,
		)
	})

	t.Run("same digest", func(t *testing.T) {
		ret, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{
				"latest":          "sha256:new",
				"20261130_232658": "sha256:old",
				"20261203_230241": "sha256:new",
			},
			"sha256:new",
		)
		require.NoError(t, err)
		require.EqualValues(t, "20261203_230241", ret)
	})
}
