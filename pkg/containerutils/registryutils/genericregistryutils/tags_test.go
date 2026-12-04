package genericregistryutils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
)

func Test_ParseVersionPinnedTag(t *testing.T) {
	t.Run("version only", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("26.04")
		require.True(t, ok)
		require.EqualValues(t, "", prefix)
		require.EqualValues(t, "26.04", version)
	})

	t.Run("single number", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("3")
		require.True(t, ok)
		require.EqualValues(t, "", prefix)
		require.EqualValues(t, "3", version)
	})

	t.Run("three part version", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("3.23.1")
		require.True(t, ok)
		require.EqualValues(t, "", prefix)
		require.EqualValues(t, "3.23.1", version)
	})

	t.Run("prefix and version", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("base-20260419.0.517065")
		require.True(t, ok)
		require.EqualValues(t, "base-", prefix)
		require.EqualValues(t, "20260419.0.517065", version)
	})

	t.Run("prefix with multiple words", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("base-devel-20260101.0.1")
		require.True(t, ok)
		require.EqualValues(t, "base-devel-", prefix)
		require.EqualValues(t, "20260101.0.1", version)
	})

	t.Run("prefix containing a number", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("py3-1.2")
		require.True(t, ok)
		require.EqualValues(t, "py3-", prefix)
		require.EqualValues(t, "1.2", version)
	})

	t.Run("v prefix", func(t *testing.T) {
		prefix, version, ok := genericregistryutils.ParseVersionPinnedTag("v1.2")
		require.True(t, ok)
		require.EqualValues(t, "v", prefix)
		require.EqualValues(t, "1.2", version)
	})

	t.Run("latest is not version pinned", func(t *testing.T) {
		_, _, ok := genericregistryutils.ParseVersionPinnedTag("latest")
		require.False(t, ok)
	})

	t.Run("named tag is not version pinned", func(t *testing.T) {
		_, _, ok := genericregistryutils.ParseVersionPinnedTag("noble")
		require.False(t, ok)
	})

	t.Run("tag with suffix is not version pinned", func(t *testing.T) {
		_, _, ok := genericregistryutils.ParseVersionPinnedTag("3.12-slim")
		require.False(t, ok)
	})

	t.Run("empty tag is not version pinned", func(t *testing.T) {
		_, _, ok := genericregistryutils.ParseVersionPinnedTag("")
		require.False(t, ok)
	})

	t.Run("IsVersionPinnedTag", func(t *testing.T) {
		require.True(t, genericregistryutils.IsVersionPinnedTag("26.04"))
		require.True(t, genericregistryutils.IsVersionPinnedTag("base-20260419.0.517065"))
		require.False(t, genericregistryutils.IsVersionPinnedTag("latest"))
	})
}

func Test_GetTagToResolve(t *testing.T) {
	t.Run("latest stays latest", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("latest")
		require.NoError(t, err)
		require.EqualValues(t, "latest", ret)
	})

	t.Run("pinned tag is replaced by latest", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("24.10")
		require.NoError(t, err)
		require.EqualValues(t, "latest", ret)
	})

	t.Run("pinned tag with three parts is replaced by latest", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("3.23.1")
		require.NoError(t, err)
		require.EqualValues(t, "latest", ret)
	})

	t.Run("single number tag is replaced by latest", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("3")
		require.NoError(t, err)
		require.EqualValues(t, "latest", ret)
	})

	t.Run("prefixed pinned tag stays unchanged", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("base-20260419.0.517065")
		require.NoError(t, err)
		require.EqualValues(t, "base-20260419.0.517065", ret)
	})

	t.Run("named tag stays unchanged", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("noble")
		require.NoError(t, err)
		require.EqualValues(t, "noble", ret)
	})

	t.Run("tag with variant suffix stays unchanged", func(t *testing.T) {
		ret, err := genericregistryutils.GetTagToResolve("3.12-slim")
		require.NoError(t, err)
		require.EqualValues(t, "3.12-slim", ret)
	})

	t.Run("empty tag", func(t *testing.T) {
		_, err := genericregistryutils.GetTagToResolve("")
		require.Error(t, err)
	})
}

func Test_CompareVersions(t *testing.T) {
	t.Run("newer major", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("26.04", "24.10"), 0)
		require.Less(t, genericregistryutils.CompareVersions("24.10", "26.04"), 0)
	})

	t.Run("compared numerically and not as text", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("10", "9"), 0)
		require.Greater(t, genericregistryutils.CompareVersions("3.10", "3.9"), 0)
	})

	t.Run("more specific version is newer", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("3.23.1", "3.23"), 0)
	})

	t.Run("arch linux style versions", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("20261129.0.632636", "20261122.0.629543"), 0)
		require.Greater(t, genericregistryutils.CompareVersions("20261129.0.632636", "20260419.0.517065"), 0)
	})

	t.Run("very long numbers do not overflow", func(t *testing.T) {
		require.Greater(t, genericregistryutils.CompareVersions("99999999999999999999999", "9999999999999999999999"), 0)
	})

	t.Run("equal versions", func(t *testing.T) {
		require.EqualValues(t, 0, genericregistryutils.CompareVersions("1.0", "1.0"))
	})
}

func Test_SortVersionPinnedTagsPreferredFirst(t *testing.T) {
	t.Run("tags without prefix first and newest first", func(t *testing.T) {
		ret := genericregistryutils.SortVersionPinnedTagsPreferredFirst(
			[]string{
				"latest",
				"base-20261122.0.629543",
				"24.04",
				"noble-20261101",
				"3.12-slim",
				"26.04",
				"base-20261129.0.632636",
				"noble",
			},
		)

		require.EqualValues(
			t,
			[]string{
				"26.04",
				"24.04",
				"base-20261129.0.632636",
				"base-20261122.0.629543",
				"noble-20261101",
			},
			ret,
		)
	})

	t.Run("compares numerically", func(t *testing.T) {
		ret := genericregistryutils.SortVersionPinnedTagsPreferredFirst([]string{"9", "10", "2"})
		require.EqualValues(t, []string{"10", "9", "2"}, ret)
	})

	t.Run("more specific version first", func(t *testing.T) {
		ret := genericregistryutils.SortVersionPinnedTagsPreferredFirst([]string{"3", "3.23", "3.23.1"})
		require.EqualValues(t, []string{"3.23.1", "3.23", "3"}, ret)
	})

	t.Run("no pinned tags", func(t *testing.T) {
		ret := genericregistryutils.SortVersionPinnedTagsPreferredFirst([]string{"latest", "noble"})
		require.Empty(t, ret)
	})

	t.Run("empty list", func(t *testing.T) {
		ret := genericregistryutils.SortVersionPinnedTagsPreferredFirst([]string{})
		require.Empty(t, ret)
	})
}

func Test_FindNewestVersionPinnedTagByPrefix(t *testing.T) {
	archTags := []string{
		"latest",
		"base",
		"base-devel",
		"base-20260419.0.517065",
		"base-20261122.0.629543",
		"base-20261129.0.632636",
		"base-20261108.0.623074",
		"base-devel-20261201.0.640000",
		"multilib-devel-20261201.0.640001",
	}

	t.Run("returns the newest tag with the same prefix", func(t *testing.T) {
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(archTags, "base-")
		require.NoError(t, err)
		require.EqualValues(t, "base-20261129.0.632636", tag)
	})

	t.Run("other prefixes are not mixed in", func(t *testing.T) {
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(archTags, "base-devel-")
		require.NoError(t, err)
		require.EqualValues(t, "base-devel-20261201.0.640000", tag)
	})

	t.Run("compares numerically", func(t *testing.T) {
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(
			[]string{"v-9.0.1", "v-10.0.1", "v-2.0.0"},
			"v-",
		)
		require.NoError(t, err)
		require.EqualValues(t, "v-10.0.1", tag)
	})

	t.Run("empty prefix only considers pure versions", func(t *testing.T) {
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(
			[]string{"latest", "noble-20261101", "24.04", "26.04"},
			"",
		)
		require.NoError(t, err)
		require.EqualValues(t, "26.04", tag)
	})

	t.Run("never returns latest", func(t *testing.T) {
		_, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix([]string{"latest", "base"}, "base-")
		require.Error(t, err)
	})

	t.Run("no tag with the prefix", func(t *testing.T) {
		_, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix(archTags, "does-not-exist-")
		require.Error(t, err)
	})

	t.Run("empty tag list", func(t *testing.T) {
		_, err := genericregistryutils.FindNewestVersionPinnedTagByPrefix([]string{}, "base-")
		require.Error(t, err)
	})
}

func Test_FindNewestVersionPinnedTagByDigest(t *testing.T) {
	t.Run("returns the newest pinned tag with the same digest", func(t *testing.T) {
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{
				"latest": "sha256:new",
				"noble":  "sha256:new",
				"26.04":  "sha256:new",
				"24.04":  "sha256:old",
				"22.04":  "sha256:older",
			},
			"sha256:new",
		)
		require.NoError(t, err)
		require.EqualValues(t, "26.04", tag)
	})

	t.Run("prefers the more specific version", func(t *testing.T) {
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{
				"3":      "sha256:abc",
				"3.23":   "sha256:abc",
				"3.23.1": "sha256:abc",
				"latest": "sha256:abc",
			},
			"sha256:abc",
		)
		require.NoError(t, err)
		require.EqualValues(t, "3.23.1", tag)
	})

	t.Run("tags without prefix are preferred over tags with prefix", func(t *testing.T) {
		// The prefixed tag has a much bigger number but must not win.
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{
				"latest":         "sha256:new",
				"noble-20261101": "sha256:new",
				"26.04":          "sha256:new",
			},
			"sha256:new",
		)
		require.NoError(t, err)
		require.EqualValues(t, "26.04", tag)
	})

	t.Run("falls back to prefixed tags if there is no tag without prefix", func(t *testing.T) {
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{
				"latest":                 "sha256:new",
				"base":                   "sha256:new",
				"base-20261129.0.632636": "sha256:new",
				"base-20261122.0.629543": "sha256:old",
			},
			"sha256:new",
		)
		require.NoError(t, err)
		require.EqualValues(t, "base-20261129.0.632636", tag)
	})

	t.Run("old pinned tag does not influence the result when latest digest is used", func(t *testing.T) {
		// This is the situation for "ubuntu:24.10": the digest of "latest" is searched,
		// not the digest of "24.10".
		tag, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{
				"latest": "sha256:new",
				"26.04":  "sha256:new",
				"24.10":  "sha256:old",
			},
			"sha256:new",
		)
		require.NoError(t, err)
		require.EqualValues(t, "26.04", tag)
	})

	t.Run("never returns latest", func(t *testing.T) {
		_, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{
				"latest": "sha256:abc",
				"noble":  "sha256:abc",
			},
			"sha256:abc",
		)
		require.Error(t, err)
	})

	t.Run("no tag with the digest", func(t *testing.T) {
		_, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{"26.04": "sha256:abc"},
			"sha256:other",
		)
		require.Error(t, err)
	})

	t.Run("empty digest", func(t *testing.T) {
		_, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(
			map[string]string{"26.04": "sha256:abc"},
			"",
		)
		require.Error(t, err)
	})

	t.Run("empty tag map", func(t *testing.T) {
		_, err := genericregistryutils.FindNewestVersionPinnedTagByDigest(map[string]string{}, "sha256:abc")
		require.Error(t, err)
	})
}
