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

type TestCaseExecutorS3ObjectExists struct {
	TestCaseExecutorBase
}

func (t *TestCaseExecutorS3ObjectExists) GetName() (string, error) {
	return "s3_object_exists", nil
}

func nativeS3ObjectExists(ctx context.Context, endpointUrl string, bucketName string, objectKey string) (bool, error) {
	client, err := nativeminioclient.NewClientFromEnvVarsByUrl(ctx, endpointUrl)
	if err != nil {
		return false, err
	}

	return nativeminioclient.ObjectExists(ctx, client, bucketName, objectKey)
}

func (t *TestCaseExecutorS3ObjectExists) Run(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor) (testutilsinterfaces.TestResult, error) {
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

	var exists bool
	var checkErr error
	if isLocalhost {
		exists, checkErr = nativeS3ObjectExists(ctx, endpoint, bucketName, objectKey)
	} else {
		exists, checkErr = commandexecutors3.ObjectExists(ctx, commandExecutor, endpoint, bucketName, objectKey)
	}

	switch {
	case checkErr != nil:
		return t.finishResult(result, tStart, false, "", fmt.Sprintf("Failed to check if the S3 object '%s' exists in bucket '%s' at '%s': %v", objectKey, bucketName, redactedEndpoint, checkErr))
	case exists:
		return t.finishResult(result, tStart, true, fmt.Sprintf("The S3 object '%s' exists in bucket '%s' at '%s'.", objectKey, bucketName, redactedEndpoint), "")
	default:
		return t.finishResult(result, tStart, false, "", fmt.Sprintf("The S3 object '%s' does not exist in bucket '%s' at '%s'.", objectKey, bucketName, redactedEndpoint))
	}
}
