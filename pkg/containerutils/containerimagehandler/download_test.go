package containerimagehandler_test

import (
	"runtime"
	"testing"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/empty"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/containerimagehandler"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/containeroptions"
)

// pushTestIndex pushes a multi architecture image index to 'reference'.
// For every architecture an own linux image is added.
func pushTestIndex(t *testing.T, reference string, architectures ...string) {
	t.Helper()

	var index v1.ImageIndex = empty.Index
	for _, architecture := range architectures {
		image := newTestImage(t)

		configFile, err := image.ConfigFile()
		require.NoError(t, err)

		configFile = configFile.DeepCopy()
		configFile.OS = "linux"
		configFile.Architecture = architecture

		image, err = mutate.ConfigFile(image, configFile)
		require.NoError(t, err)

		index = mutate.AppendManifests(index, mutate.IndexAddendum{
			Add: image,
			Descriptor: v1.Descriptor{
				Platform: &v1.Platform{OS: "linux", Architecture: architecture},
			},
		})
	}

	ref, err := name.ParseReference(reference)
	require.NoError(t, err)

	require.NoError(t, remote.WriteIndex(ref, index))
}

func requireImageArchitecture(t *testing.T, image v1.Image, expected string) {
	t.Helper()

	configFile, err := image.ConfigFile()
	require.NoError(t, err)
	require.EqualValues(t, expected, configFile.Architecture)
	require.EqualValues(t, "linux", configFile.OS)
}

func Test_DownloadImage(t *testing.T) {
	ctx := getCtx()

	server := newTestRegistry()
	defer server.Close()

	host := getRegistryHost(server)

	// Contains the host architecture and one other architecture, so the
	// default can be distinguished from an explicitly selected architecture.
	otherArchitecture := "arm64"
	if runtime.GOARCH == "arm64" {
		otherArchitecture = "amd64"
	}

	reference := host + "/test/download-multi-arch:v1"
	pushTestIndex(t, reference, runtime.GOARCH, otherArchitecture)

	t.Run("nil options use the host architecture", func(t *testing.T) {
		image, ref, err := containerimagehandler.DownloadImage(ctx, reference, nil)
		require.NoError(t, err)
		require.NotNil(t, ref)

		requireImageArchitecture(t, image, runtime.GOARCH)
	})

	t.Run("unset architecture uses the host architecture", func(t *testing.T) {
		image, _, err := containerimagehandler.DownloadImage(ctx, reference, &containeroptions.DownloadImageOptions{})
		require.NoError(t, err)

		requireImageArchitecture(t, image, runtime.GOARCH)
	})

	t.Run("explicit architecture is used", func(t *testing.T) {
		image, _, err := containerimagehandler.DownloadImage(ctx, reference, &containeroptions.DownloadImageOptions{
			Architecture: otherArchitecture,
		})
		require.NoError(t, err)

		requireImageArchitecture(t, image, otherArchitecture)
	})

	t.Run("explicit host architecture is used", func(t *testing.T) {
		image, _, err := containerimagehandler.DownloadImage(ctx, reference, &containeroptions.DownloadImageOptions{
			Architecture: runtime.GOARCH,
		})
		require.NoError(t, err)

		requireImageArchitecture(t, image, runtime.GOARCH)
	})

	t.Run("architecture not provided by the image returns an error", func(t *testing.T) {
		_, _, err := containerimagehandler.DownloadImage(ctx, reference, &containeroptions.DownloadImageOptions{
			Architecture: "this-architecture-does-not-exist",
		})
		require.Error(t, err)
	})

	t.Run("empty image name returns an error", func(t *testing.T) {
		_, _, err := containerimagehandler.DownloadImage(ctx, "", nil)
		require.Error(t, err)
	})
}
