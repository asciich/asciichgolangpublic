package containerimagehandler

import (
	"context"
	"strings"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/tarball"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/containeroptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/tempfiles"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// DownloadImage downloads the container image 'imageNameAndTag'.
//
// The architecture of the image can be set explicitly using 'options.Architecture'
// (e.g. "amd64" or "arm64"). If it is not set, or 'options' is nil,
// the architecture of the host is used.
//
// The platform OS is always "linux".
// An error is returned if the image does not provide the requested architecture.
func DownloadImage(ctx context.Context, imageNameAndTag string, options *containeroptions.DownloadImageOptions) (v1.Image, name.Reference, error) {
	if imageNameAndTag == "" {
		return nil, nil, tracederrors.TracedErrorEmptyString("imageNameAndTag")
	}

	architecture := options.GetArchitectureOrDefault()

	logging.LogInfoByCtxf(ctx, "Download container image '%s' for architecture '%s' started.", imageNameAndTag, architecture)

	if !strings.Contains(imageNameAndTag, ":") {
		imageNameAndTag += ":latest"
		logging.LogInfoByCtxf(ctx, "Going to download latest: '%s'", imageNameAndTag)
	}

	ref, err := name.ParseReference(imageNameAndTag)
	if err != nil {
		return nil, nil, tracederrors.TracedErrorf("Failed parse reference to download container image archive '%s': %w", imageNameAndTag, err)
	}

	img, err := remote.Image(
		ref,
		remote.WithContext(ctx),
		remote.WithPlatform(v1.Platform{OS: "linux", Architecture: architecture}),
	)
	if err != nil {
		return nil, nil, tracederrors.TracedErrorf("Failed to get remote image descriptor to download container image '%s' for architecture '%s': %w", imageNameAndTag, architecture, err)
	}

	logging.LogInfoByCtxf(ctx, "Download container image '%s' for architecture '%s' finished.", imageNameAndTag, architecture)

	return img, ref, nil
}

func DownloadImageAsArchive(ctx context.Context, imageNameAndTag string, outputPath string) error {
	if imageNameAndTag == "" {
		return tracederrors.TracedErrorEmptyString("imageNameAndTag")
	}

	if outputPath == "" {
		return tracederrors.TracedErrorEmptyString("outputPath")
	}

	logging.LogInfoByCtxf(ctx, "Download container image '%s' as archive '%s' started.", imageNameAndTag, outputPath)

	// No options: The architecture of the host is used.
	img, ref, err := DownloadImage(ctx, imageNameAndTag, nil)
	if err != nil {
		return err
	}

	err = nativefiles.Create(ctx, outputPath, &filesoptions.CreateOptions{})
	if err != nil {
		return tracederrors.TracedErrorf("Failed to creat outputPath to download container image '%s' as archive '%s': %w", imageNameAndTag, outputPath, err)
	}

	f, err := nativefiles.OpenAsWriteCloser(ctx, outputPath, &filesoptions.WriteOptions{})
	if err != nil {
		return err
	}
	defer f.Close()

	err = tarball.Write(ref, img, f)
	if err != nil {
		return tracederrors.TracedErrorf("Failed to download container image '%s' as archive '%s': %w", imageNameAndTag, outputPath, err)
	}

	logging.LogChangedByCtxf(ctx, "Downloaded container image '%s' as archive '%s'.", imageNameAndTag, outputPath)

	logging.LogInfoByCtxf(ctx, "Download container image '%s' as archive '%s' finished.", imageNameAndTag, outputPath)

	return nil
}

func DownloadImageAsTeporaryArchive(ctx context.Context, imageNameAndTag string) (string, error) {
	tempFile, err := tempfiles.CreateNamedTemporaryFile(ctx, strings.ReplaceAll(imageNameAndTag, ":", "_"))
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Going to download container image '%s' to temporary file '%s'.", imageNameAndTag, tempFile)

	err = DownloadImageAsArchive(ctx, imageNameAndTag, tempFile)
	if err != nil {
		return "", err
	}

	return tempFile, nil
}
