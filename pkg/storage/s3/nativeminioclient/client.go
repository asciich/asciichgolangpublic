package nativeminioclient

import (
	"context"
	"os"

	"github.com/minio/madmin-go/v3"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"github.com/asciich/asciichgolangpublic/pkg/environmentvariables"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/s3options"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

// Name of the env var used by the AWS CLI and the AWS SDKs to hold the access key.
const ENV_VAR_AWS_ACCESS_KEY_ID = "AWS_ACCESS_KEY_ID"

// Legacy name of the env var holding the access key.
// It is only used if AWS_ACCESS_KEY_ID is not set.
const ENV_VAR_DEFAULT_ACCESS_KEY = "AWS_ACCESS_KEY"

const ENV_VAR_DEFAULT_SECRET_ACCESS_KEY = "AWS_SECRET_ACCESS_KEY"

// Returns the options used to parse the S3 endpoint URLs.
// If the endpoint has no scheme "https" is used.
func GetUrlParseOptions() *urlsoptions.ParseOptions {
	return &urlsoptions.ParseOptions{
		DefaultScheme: "https",
	}
}

// Reads the access key from the env vars.
//
// AWS_ACCESS_KEY_ID is preferred. The legacy AWS_ACCESS_KEY is used if AWS_ACCESS_KEY_ID is not set.
func getAccessKeyFromEnvVars(ctx context.Context) (string, error) {
	if os.Getenv(ENV_VAR_AWS_ACCESS_KEY_ID) == "" && os.Getenv(ENV_VAR_DEFAULT_ACCESS_KEY) != "" {
		return environmentvariables.GetEnvValueAsString(ctx, ENV_VAR_DEFAULT_ACCESS_KEY, false)
	}

	return environmentvariables.GetEnvValueAsString(ctx, ENV_VAR_AWS_ACCESS_KEY_ID, false)
}

func NewClientFromEnvVars(ctx context.Context, endpoint string, options *s3options.NewS3ClientOptions) (*minio.Client, error) {
	if options == nil {
		options = &s3options.NewS3ClientOptions{}
	}

	accessKey, err := getAccessKeyFromEnvVars(ctx)
	if err != nil {
		return nil, err
	}

	secretKey, err := environmentvariables.GetEnvValueAsString(ctx, ENV_VAR_DEFAULT_SECRET_ACCESS_KEY, false)
	if err != nil {
		return nil, err
	}

	return NewClient(endpoint, accessKey, secretKey, options)
}

// Creates a client for the given endpoint URL like "https://s3.example.com".
//
// The credentials are read from the env vars AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY.
// The scheme of the URL decides if TLS is used. If the URL has no scheme "https" is used.
func NewClientFromEnvVarsByUrl(ctx context.Context, endpointUrl string) (*minio.Client, error) {
	if endpointUrl == "" {
		return nil, tracederrors.TracedErrorEmptyString("endpointUrl")
	}

	parsedUrl, err := urlsutils.ParseUrl(ctx, endpointUrl, GetUrlParseOptions())
	if err != nil {
		return nil, err
	}

	return NewClientFromEnvVars(
		ctx,
		parsedUrl.Host,
		&s3options.NewS3ClientOptions{
			UseTLS: parsedUrl.Scheme == "https",
		},
	)
}

func NewClient(endoint string, accessKey string, secretKey string, options *s3options.NewS3ClientOptions) (*minio.Client, error) {
	if endoint == "" {
		return nil, tracederrors.TracedErrorEmptyString("endpoint")
	}

	if options == nil {
		options = &s3options.NewS3ClientOptions{}
	}

	client, err := minio.New(endoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: options.UseTLS,
	})
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create minio client for '%s': %w", endoint, err)
	}

	return client, err
}

// NewAdminClient creates a new madmin admin client for server management operations
func NewAdminClient(endpoint string, accessKey string, secretKey string, options *s3options.NewS3ClientOptions) (*madmin.AdminClient, error) {
	if endpoint == "" {
		return nil, tracederrors.TracedErrorEmptyString("endpoint")
	}

	if options == nil {
		options = &s3options.NewS3ClientOptions{}
	}

	adminClient, err := madmin.NewWithOptions(endpoint, &madmin.Options{
		Creds:  credentials.NewStaticV4(accessKey, secretKey, ""),
		Secure: options.UseTLS,
	})
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to create madmin admin client for '%s': %w", endpoint, err)
	}

	return adminClient, nil
}

// NewAdminClientFromEnvVars creates a new admin client using credentials from environment variables
func NewAdminClientFromEnvVars(ctx context.Context, endpoint string, options *s3options.NewS3ClientOptions) (*madmin.AdminClient, error) {
	accessKey, err := getAccessKeyFromEnvVars(ctx)
	if err != nil {
		return nil, err
	}

	secretKey, err := environmentvariables.GetEnvValueAsString(ctx, ENV_VAR_DEFAULT_SECRET_ACCESS_KEY, false)
	if err != nil {
		return nil, err
	}

	return NewAdminClient(endpoint, accessKey, secretKey, options)
}
