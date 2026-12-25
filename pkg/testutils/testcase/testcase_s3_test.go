package testcase_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testcase"
)

func TestGetEndpoint(t *testing.T) {
	t.Run("returns endpoint", func(t *testing.T) {
		tc := &testcase.TestCase{Endpoint: "https://s3.example.com"}
		endpoint, err := tc.GetEndpoint()
		require.NoError(t, err)
		require.EqualValues(t, "https://s3.example.com", endpoint)
	})

	t.Run("error when empty", func(t *testing.T) {
		tc := &testcase.TestCase{}
		_, err := tc.GetEndpoint()
		require.Error(t, err)
		require.Contains(t, err.Error(), "endpoint not set")
	})
}

func TestGetBucket(t *testing.T) {
	t.Run("returns bucket", func(t *testing.T) {
		tc := &testcase.TestCase{Bucket: "my-bucket"}
		bucket, err := tc.GetBucket()
		require.NoError(t, err)
		require.EqualValues(t, "my-bucket", bucket)
	})

	t.Run("error when empty", func(t *testing.T) {
		tc := &testcase.TestCase{}
		_, err := tc.GetBucket()
		require.Error(t, err)
		require.Contains(t, err.Error(), "bucket not set")
	})
}

func TestGetObjectKey(t *testing.T) {
	t.Run("returns object key", func(t *testing.T) {
		tc := &testcase.TestCase{ObjectKey: "path/to/object"}
		objectKey, err := tc.GetObjectKey()
		require.NoError(t, err)
		require.EqualValues(t, "path/to/object", objectKey)
	})

	t.Run("error when empty", func(t *testing.T) {
		tc := &testcase.TestCase{}
		_, err := tc.GetObjectKey()
		require.Error(t, err)
		require.Contains(t, err.Error(), "object_key not set")
	})
}

func TestS3TestTypesAreRegistered(t *testing.T) {
	for _, testType := range []string{"s3_bucket_exists", "s3_object_exists", "s3_create_multipart_upload"} {
		t.Run(testType, func(t *testing.T) {
			executor, err := testcase.GetTestCaseExecutorByTestType(testType, &testcase.TestCase{})
			require.NoError(t, err)

			name, err := executor.GetName()
			require.NoError(t, err)
			require.EqualValues(t, testType, name)
		})
	}
}
