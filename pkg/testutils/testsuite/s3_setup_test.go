package testsuite_test

import (
	"context"
	"testing"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/dockeroptions"
	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/nativedocker"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/randomgenerator"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/minioutils"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/nativeminioclient"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/s3options"
)

// A MinIO server running in a container for testing.
type MinioTestServer struct {
	// URL of the S3 endpoint
	Endpoint string

	// Client to prepare the test environment.
	Client *minio.Client
}

// Starts a MinIO server in a container and sets the env vars AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY
// for the duration of the test. The container is removed when the test is finished.
func StartMinioForTest(ctx context.Context, t testing.TB, containerName string) *MinioTestServer {
	t.Helper()

	const accessKey = "minioadmin"
	secretKey, err := randomgenerator.GetRandomString(10)
	require.NoError(t, err)

	err = nativedocker.RemoveContainer(ctx, containerName, &dockeroptions.RemoveOptions{Force: true})
	require.NoError(t, err)

	container, err := nativedocker.RunContainer(ctx, &dockeroptions.DockerRunContainerOptions{
		Name:      containerName,
		ImageName: minioutils.MINIO_DOCKER_IMAGE,
		Command:   []string{"server", "/data", "--console-address", ":9001"},
		Ports:     []string{"9000:9000"},
		AdditionalEnvVars: map[string]string{
			"MINIO_ROOT_USER":     accessKey,
			"MINIO_ROOT_PASSWORD": secretKey,
		},
		WaitForPortsOpen: true,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		container.Remove(ctx, &dockeroptions.RemoveOptions{Force: true})
	})

	t.Setenv("AWS_ACCESS_KEY_ID", accessKey)
	t.Setenv("AWS_SECRET_ACCESS_KEY", secretKey)

	client, err := nativeminioclient.NewClient("localhost:9000", accessKey, secretKey, &s3options.NewS3ClientOptions{})
	require.NoError(t, err)

	// Wait until the server answers requests:
	require.Eventually(t, func() bool {
		_, err := nativeminioclient.ListBuckets(contextutils.WithSilent(ctx), client)
		return err == nil
	}, 30*time.Second, 500*time.Millisecond)

	return &MinioTestServer{
		Endpoint: "http://localhost:9000",
		Client:   client,
	}
}
