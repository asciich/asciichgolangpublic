package testsuite_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/tempfiles"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/nativeminioclient"
	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/s3options"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testsuite"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testutilsoptions"
)

// The credentials are read from the env vars AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY.
// StartMinioForTest sets them for the started MinIO server.
//
// Running this test over a SSH jumphost requires the aws CLI and the credential env vars on the jumphost.
// Therefore only the localhost example is available, see testsuite.spec.md.
func Test_Example_S3ObjectExists(t *testing.T) {
	// Use a context with verbose output:
	ctx := contextutils.ContextVerbose()

	// Start a MinIO server as S3 storage for testing:
	server := StartMinioForTest(ctx, t, "test-testsuite-s3-object-exists")

	// Ensure the bucket and the object to check exist:
	const bucketName = "test-object-exists"
	const objectKey = "_perm_test"
	err := nativeminioclient.CreateBucket(ctx, server.Client, bucketName, &s3options.CreateBucketOptions{})
	require.NoError(t, err)

	err = nativeminioclient.CreateObjectFromString(ctx, server.Client, bucketName, objectKey, "test\n")
	require.NoError(t, err)

	// Define the testsuite as temporary file:
	testSuitePath, err := tempfiles.CreateTemporaryFileFromContentString(ctx, `---
name: "S3 object exists"
test_cases:
  - name: "Test object exists"
    test_type: s3_object_exists
    endpoint: `+server.Endpoint+`
    bucket: `+bucketName+`
    object_key: `+objectKey+`
    description: "Check that an existing object is detected"

  - name: "Test nonexistent object"
    test_type: s3_object_exists
    endpoint: `+server.Endpoint+`
    bucket: `+bucketName+`
    object_key: object-does-not-exist
    description: "Check that a nonexistent object is detected"
`)
	require.NoError(t, err)
	defer nativefiles.Delete(ctx, testSuitePath, &filesoptions.DeleteOptions{})

	// Use LogRecorder to verify no SSH commands are used for localhost tests
	ctx, logRecorder := logging.WithLogRecorder(ctx)

	// Run the test suite
	result, err := testsuite.RunFromFilePath(ctx, testSuitePath, &testutilsoptions.RunTestSuiteOptions{})
	require.NoError(t, err)

	// Verify no SSH commands were used (localhost test)
	logOutput := logRecorder.String()
	require.False(t, strings.Contains(logOutput, "Exec command 'ssh"), "No SSH commands should be used for localhost tests")

	// We can get the number of passed and failed test cases from the result:
	passed, err := result.GetNPassed(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, passed)

	failed, err := result.GetNFailed(ctx)
	require.NoError(t, err)
	require.EqualValues(t, 1, failed)

	// We can log the result
	err = result.LogResult(ctx)
	require.NoError(t, err)

	// The overall status is failed (because one test failed as expected):
	isPassed, err := result.IsPassed(ctx)
	require.NoError(t, err)
	require.False(t, isPassed)
}
