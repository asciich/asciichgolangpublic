package registryutils_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/nativeregistryutils"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/registryutils/testregistry"
)

type registryImplementation struct {
	Name                                  string
	GetNewestVersionPinnedImageIdentifier func(ctx context.Context, imageName string) (string, error)
}

func getRegistryImplementations() []registryImplementation {
	return []registryImplementation{
		{"convenience", registryutils.GetNewestVersionPinnedImageIdentifier},
		{"native", nativeregistryutils.GetNewestVersionPinnedImageIdentifier},
	}
}

// Tests against Docker Hub. These need internet access.
func Test_GetNewestVersionPinnedImageIdentifier(t *testing.T) {
	for _, impl := range getRegistryImplementations() {
		impl := impl

		t.Run(impl.Name+"_image without tag returns pinned identifier", func(t *testing.T) {
			ret, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "ubuntu")
			require.NoError(t, err)
			require.Regexp(t, `^ubuntu:\d+\.\d+$`, ret)
			require.NotEqual(t, "ubuntu:latest", ret)
		})

		t.Run(impl.Name+"_latest tag returns the same as no tag", func(t *testing.T) {
			withoutTag, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "ubuntu")
			require.NoError(t, err)

			withLatest, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "ubuntu:latest")
			require.NoError(t, err)

			require.EqualValues(t, withoutTag, withLatest)
		})

		t.Run(impl.Name+"_older pinned tag returns the newest release", func(t *testing.T) {
			withoutTag, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "ubuntu")
			require.NoError(t, err)

			withOldTag, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "ubuntu:24.10")
			require.NoError(t, err)

			require.EqualValues(t, withoutTag, withOldTag)
			require.NotEqual(t, "ubuntu:24.10", withOldTag)
		})

		t.Run(impl.Name+"_current pinned tag returns the newest release", func(t *testing.T) {
			withoutTag, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "ubuntu")
			require.NoError(t, err)

			// Use the result as input again. The result must be stable.
			again, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), withoutTag)
			require.NoError(t, err)

			require.EqualValues(t, withoutTag, again)
		})

		t.Run(impl.Name+"_prefixed tag keeps the prefix and returns the newest version", func(t *testing.T) {
			const oldTag = "archlinux:base-20260419.0.517065"

			ret, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), oldTag)
			require.NoError(t, err)
			require.Regexp(t, `^archlinux:base-\d+\.\d+\.\d+$`, ret)
			require.NotEqual(t, oldTag, ret)
		})

		t.Run(impl.Name+"_prefixed tag result is stable", func(t *testing.T) {
			first, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "archlinux:base-20260419.0.517065")
			require.NoError(t, err)

			again, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), first)
			require.NoError(t, err)

			require.EqualValues(t, first, again)
		})

		t.Run(impl.Name+"_image without pure version tag falls back to prefixed tag", func(t *testing.T) {
			withoutTag, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "archlinux")
			require.NoError(t, err)
			require.Regexp(t, `^archlinux:base-\d+\.\d+\.\d+$`, withoutTag)

			// "latest" and the newest "base-<version>" must be the same.
			fromPrefix, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "archlinux:base-20260419.0.517065")
			require.NoError(t, err)

			require.EqualValues(t, withoutTag, fromPrefix)
		})

		t.Run(impl.Name+"_empty image name returns error", func(t *testing.T) {
			_, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_not existing image returns error", func(t *testing.T) {
			_, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "asciich/this-image-does-not-exist-12345")
			require.Error(t, err)
		})

		t.Run(impl.Name+"_not existing prefix returns error", func(t *testing.T) {
			_, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), "ubuntu:this-prefix-does-not-exist-20260101")
			require.Error(t, err)
		})
	}
}

// Tests against a fake private registry. These need no internet access.
func Test_GetNewestVersionPinnedImageIdentifier_PrivateRegistry(t *testing.T) {
	const (
		manifestNew = `{"release":"26.04"}`
		manifestOld = `{"release":"25.04"}`
	)

	registry := testregistry.Start(
		"ubuntu",
		map[string]string{
			"latest": manifestNew,
			"26.04":  manifestNew,
			"25.04":  manifestOld,
		},
		0,
	)
	defer registry.Close()

	host := registry.GetHostPort()

	for _, impl := range getRegistryImplementations() {
		impl := impl

		t.Run(impl.Name+"_private registry latest returns identifier including the registry", func(t *testing.T) {
			ret, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), host+"/ubuntu:latest")
			require.NoError(t, err)
			require.EqualValues(t, host+"/ubuntu:26.04", ret)
		})

		t.Run(impl.Name+"_private registry without tag", func(t *testing.T) {
			ret, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), host+"/ubuntu")
			require.NoError(t, err)
			require.EqualValues(t, host+"/ubuntu:26.04", ret)
		})

		t.Run(impl.Name+"_private registry older pinned tag returns the newest release", func(t *testing.T) {
			ret, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), host+"/ubuntu:25.04")
			require.NoError(t, err)
			require.EqualValues(t, host+"/ubuntu:26.04", ret)
		})

		t.Run(impl.Name+"_private registry unknown repository returns error", func(t *testing.T) {
			_, err := impl.GetNewestVersionPinnedImageIdentifier(context.Background(), host+"/does-not-exist:latest")
			require.Error(t, err)
		})
	}
}
