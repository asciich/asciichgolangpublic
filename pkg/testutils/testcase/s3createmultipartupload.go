package testcase

import (
	"context"
	"fmt"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/commandexecutors3"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/nativeminioclient"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testresults"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testutilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type TestCaseExecutorS3CreateMultipartUpload struct {
	TestCaseExecutorBase
}

func (t *TestCaseExecutorS3CreateMultipartUpload) GetName() (string, error) {
	return "s3_create_multipart_upload", nil
}

// Creates a multipart upload and aborts it again to not leave an incomplete upload behind.
func nativeS3CreateAndAbortMultipartUpload(ctx context.Context, endpointUrl string, bucketName string, objectKey string) error {
	client, err := nativeminioclient.NewClientFromEnvVarsByUrl(ctx, endpointUrl)
	if err != nil {
		return err
	}

	uploadId, err := nativeminioclient.CreateMultipartUpload(ctx, client, bucketName, objectKey)
	if err != nil {
		return err
	}

	err = nativeminioclient.AbortMultipartUpload(ctx, client, bucketName, objectKey, uploadId)
	if err != nil {
		return tracederrors.TracedErrorf("The multipart upload '%s' was created but could not be aborted: %w", uploadId, err)
	}

	return nil
}

// Creates a multipart upload and aborts it again to not leave an incomplete upload behind.
func commandExecutorS3CreateAndAbortMultipartUpload(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, endpointUrl string, bucketName string, objectKey string) error {
	uploadId, err := commandexecutors3.CreateMultipartUpload(ctx, commandExecutor, endpointUrl, bucketName, objectKey)
	if err != nil {
		return err
	}

	err = commandexecutors3.AbortMultipartUpload(ctx, commandExecutor, endpointUrl, bucketName, objectKey, uploadId)
	if err != nil {
		return tracederrors.TracedErrorf("The multipart upload '%s' was created but could not be aborted: %w", uploadId, err)
	}

	return nil
}

func (t *TestCaseExecutorS3CreateMultipartUpload) Run(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor) (testutilsinterfaces.TestResult, error) {
	tStart := time.Now()

	name, err := t.GetTestCaseName()
	if err != nil {
		return nil, err
	}

	result := &testresults.TestCaseResult{
		Name: name,
	}

	if commandExecutor == nil {
		return nil, tracederrors.TracedErrorNil("commandExecutor")
	}

	bucketName, err := t.GetBucket()
	if err != nil {
		return nil, err
	}

	objectKey, err := t.GetObjectKey()
	if err != nil {
		return nil, err
	}

	endpointUrl, err := t.getS3EndpointUrl(ctx)
	if err != nil {
		return nil, err
	}

	endpoint := endpointUrl.String()
	redactedEndpoint := endpointUrl.Redacted()

	// Check if running on localhost or remote
	isLocalhost, err := commandExecutor.IsRunningOnLocalhost()
	if err != nil {
		return nil, err
	}

	var createErr error
	if isLocalhost {
		createErr = nativeS3CreateAndAbortMultipartUpload(ctx, endpoint, bucketName, objectKey)
	} else {
		createErr = commandExecutorS3CreateAndAbortMultipartUpload(ctx, commandExecutor, endpoint, bucketName, objectKey)
	}

	if createErr != nil {
		return t.finishResult(result, tStart, false, "", fmt.Sprintf("Failed to create a multipart upload for the S3 object '%s' in bucket '%s' at '%s': %v", objectKey, bucketName, redactedEndpoint, createErr))
	}

	return t.finishResult(result, tStart, true, fmt.Sprintf("A multipart upload for the S3 object '%s' in bucket '%s' at '%s' was created (and aborted again).", objectKey, bucketName, redactedEndpoint), "")
}
