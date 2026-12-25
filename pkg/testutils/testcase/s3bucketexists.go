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

type TestCaseExecutorS3BucketExists struct {
	TestCaseExecutorBase
}

func (t *TestCaseExecutorS3BucketExists) GetName() (string, error) {
	return "s3_bucket_exists", nil
}

func nativeS3BucketExists(ctx context.Context, endpointUrl string, bucketName string) (bool, error) {
	client, err := nativeminioclient.NewClientFromEnvVarsByUrl(ctx, endpointUrl)
	if err != nil {
		return false, err
	}

	return nativeminioclient.BucketExists(ctx, client, bucketName)
}

func (t *TestCaseExecutorS3BucketExists) Run(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor) (testutilsinterfaces.TestResult, error) {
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
		exists, checkErr = nativeS3BucketExists(ctx, endpoint, bucketName)
	} else {
		exists, checkErr = commandexecutors3.BucketExists(ctx, commandExecutor, endpoint, bucketName)
	}

	switch {
	case checkErr != nil:
		return t.finishResult(result, tStart, false, "", fmt.Sprintf("Failed to check if the S3 bucket '%s' exists at '%s': %v", bucketName, redactedEndpoint, checkErr))
	case exists:
		return t.finishResult(result, tStart, true, fmt.Sprintf("The S3 bucket '%s' exists at '%s'.", bucketName, redactedEndpoint), "")
	default:
		return t.finishResult(result, tStart, false, "", fmt.Sprintf("The S3 bucket '%s' does not exist at '%s'.", bucketName, redactedEndpoint))
	}
}
