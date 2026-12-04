package genericregistryutils_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/genericregistryutils"
)

func Test_ParseImageName(t *testing.T) {
	t.Run("official image without tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("ubuntu")
		require.NoError(t, err)
		require.EqualValues(t, "docker.io", registry)
		require.EqualValues(t, "library/ubuntu", repo)
		require.EqualValues(t, "latest", tag)
	})

	t.Run("official image with tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("ubuntu:latest")
		require.NoError(t, err)
		require.EqualValues(t, "docker.io", registry)
		require.EqualValues(t, "library/ubuntu", repo)
		require.EqualValues(t, "latest", tag)
	})

	t.Run("official image with prefixed tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("archlinux:base-20260419.0.517065")
		require.NoError(t, err)
		require.EqualValues(t, "docker.io", registry)
		require.EqualValues(t, "library/archlinux", repo)
		require.EqualValues(t, "base-20260419.0.517065", tag)
	})

	t.Run("docker hub user image with tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("user/image:1.2")
		require.NoError(t, err)
		require.EqualValues(t, "docker.io", registry)
		require.EqualValues(t, "user/image", repo)
		require.EqualValues(t, "1.2", tag)
	})

	t.Run("explicit docker.io", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("docker.io/ubuntu:24.04")
		require.NoError(t, err)
		require.EqualValues(t, "docker.io", registry)
		require.EqualValues(t, "library/ubuntu", repo)
		require.EqualValues(t, "24.04", tag)
	})

	t.Run("docker hub alias", func(t *testing.T) {
		registry, repo, _, err := genericregistryutils.ParseImageName("registry-1.docker.io/library/ubuntu")
		require.NoError(t, err)
		require.EqualValues(t, "docker.io", registry)
		require.EqualValues(t, "library/ubuntu", repo)
	})

	t.Run("private registry with tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("harbor.example.com/ubuntu:latest")
		require.NoError(t, err)
		require.EqualValues(t, "harbor.example.com", registry)
		require.EqualValues(t, "ubuntu", repo)
		require.EqualValues(t, "latest", tag)
	})

	t.Run("private registry without tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("harbor.example.com/ubuntu")
		require.NoError(t, err)
		require.EqualValues(t, "harbor.example.com", registry)
		require.EqualValues(t, "ubuntu", repo)
		require.EqualValues(t, "latest", tag)
	})

	t.Run("private registry with nested repository", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("harbor.example.com/project/team/app:1.0")
		require.NoError(t, err)
		require.EqualValues(t, "harbor.example.com", registry)
		require.EqualValues(t, "project/team/app", repo)
		require.EqualValues(t, "1.0", tag)
	})

	t.Run("private registry with port and tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("localhost:5000/app:2.1")
		require.NoError(t, err)
		require.EqualValues(t, "localhost:5000", registry)
		require.EqualValues(t, "app", repo)
		require.EqualValues(t, "2.1", tag)
	})

	t.Run("private registry with port and without tag", func(t *testing.T) {
		registry, repo, tag, err := genericregistryutils.ParseImageName("127.0.0.1:5000/app")
		require.NoError(t, err)
		require.EqualValues(t, "127.0.0.1:5000", registry)
		require.EqualValues(t, "app", repo)
		require.EqualValues(t, "latest", tag)
	})

	t.Run("empty name", func(t *testing.T) {
		_, _, _, err := genericregistryutils.ParseImageName("")
		require.Error(t, err)
	})

	t.Run("empty tag", func(t *testing.T) {
		_, _, _, err := genericregistryutils.ParseImageName("ubuntu:")
		require.Error(t, err)
	})

	t.Run("empty repository", func(t *testing.T) {
		_, _, _, err := genericregistryutils.ParseImageName("harbor.example.com/")
		require.Error(t, err)
	})

	t.Run("digest", func(t *testing.T) {
		_, _, _, err := genericregistryutils.ParseImageName("ubuntu@sha256:abc")
		require.Error(t, err)
	})
}

func Test_GetRegistryBaseUrl(t *testing.T) {
	t.Run("remote registry uses https", func(t *testing.T) {
		ret, err := genericregistryutils.GetRegistryBaseUrl("harbor.example.com")
		require.NoError(t, err)
		require.EqualValues(t, "https://harbor.example.com", ret)
	})

	t.Run("remote registry with port uses https", func(t *testing.T) {
		ret, err := genericregistryutils.GetRegistryBaseUrl("harbor.example.com:8443")
		require.NoError(t, err)
		require.EqualValues(t, "https://harbor.example.com:8443", ret)
	})

	t.Run("localhost uses http", func(t *testing.T) {
		ret, err := genericregistryutils.GetRegistryBaseUrl("localhost:5000")
		require.NoError(t, err)
		require.EqualValues(t, "http://localhost:5000", ret)
	})

	t.Run("loopback ip uses http", func(t *testing.T) {
		ret, err := genericregistryutils.GetRegistryBaseUrl("127.0.0.1:41234")
		require.NoError(t, err)
		require.EqualValues(t, "http://127.0.0.1:41234", ret)
	})

	t.Run("empty registry", func(t *testing.T) {
		_, err := genericregistryutils.GetRegistryBaseUrl("")
		require.Error(t, err)
	})
}

func Test_GetImageIdentifier(t *testing.T) {
	t.Run("official docker hub image", func(t *testing.T) {
		require.EqualValues(t, "ubuntu:26.04", genericregistryutils.GetImageIdentifier("docker.io", "library/ubuntu", "26.04"))
	})

	t.Run("official docker hub image with prefixed tag", func(t *testing.T) {
		require.EqualValues(
			t,
			"archlinux:base-20261129.0.632636",
			genericregistryutils.GetImageIdentifier("docker.io", "library/archlinux", "base-20261129.0.632636"),
		)
	})

	t.Run("docker hub user image", func(t *testing.T) {
		require.EqualValues(t, "user/image:1.0", genericregistryutils.GetImageIdentifier("docker.io", "user/image", "1.0"))
	})

	t.Run("private registry", func(t *testing.T) {
		require.EqualValues(
			t,
			"harbor.example.com/ubuntu:26.04",
			genericregistryutils.GetImageIdentifier("harbor.example.com", "ubuntu", "26.04"),
		)
	})

	t.Run("private registry with port and nested repository", func(t *testing.T) {
		require.EqualValues(
			t,
			"localhost:5000/team/app:1.0",
			genericregistryutils.GetImageIdentifier("localhost:5000", "team/app", "1.0"),
		)
	})
}
