package testsuite_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testsuite"
)

func Test_LoadS3TestCases(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	loaded, err := testsuite.LoadFromBytes(ctx, []byte(`---
name: "S3 yaml"
test_cases:
  - name: "bucket"
    test_type: s3_bucket_exists
    endpoint: https://s3.example.com
    bucket: my-bucket

  - name: "object"
    test_type: s3_object_exists
    endpoint: https://s3.example.com
    bucket: my-bucket
    object_key: path/to/object

  - name: "multipart"
    test_type: s3_create_multipart_upload
    endpoint: s3.example.com
    bucket: my-bucket
    object_key: _perm_test2
`))
	require.NoError(t, err)

	suite, ok := loaded.(*testsuite.TestSuite)
	require.True(t, ok)
	require.Len(t, suite.TestCases, 3)

	t.Run("bucket", func(t *testing.T) {
		tc := suite.TestCases[0]

		endpoint, err := tc.GetEndpoint()
		require.NoError(t, err)
		require.EqualValues(t, "https://s3.example.com", endpoint)

		bucket, err := tc.GetBucket()
		require.NoError(t, err)
		require.EqualValues(t, "my-bucket", bucket)

		_, err = tc.GetObjectKey()
		require.Error(t, err)
	})

	t.Run("object", func(t *testing.T) {
		tc := suite.TestCases[1]

		bucket, err := tc.GetBucket()
		require.NoError(t, err)
		require.EqualValues(t, "my-bucket", bucket)

		objectKey, err := tc.GetObjectKey()
		require.NoError(t, err)
		require.EqualValues(t, "path/to/object", objectKey)
	})

	t.Run("multipart with endpoint without scheme", func(t *testing.T) {
		tc := suite.TestCases[2]

		endpoint, err := tc.GetEndpoint()
		require.NoError(t, err)
		require.EqualValues(t, "s3.example.com", endpoint)

		objectKey, err := tc.GetObjectKey()
		require.NoError(t, err)
		require.EqualValues(t, "_perm_test2", objectKey)
	})
}

func Test_S3TestCaseWithMissingFieldsAbortsTheSuite(t *testing.T) {
	ctx := contextutils.ContextVerbose()

	for _, testType := range []string{"s3_bucket_exists", "s3_object_exists", "s3_create_multipart_upload"} {
		t.Run(testType+" without bucket", func(t *testing.T) {
			loaded, err := testsuite.LoadFromBytes(ctx, []byte(`---
name: "S3 missing bucket"
test_cases:
  - name: "missing bucket"
    test_type: `+testType+`
    endpoint: https://s3.example.com
    object_key: some-object
`))
			require.NoError(t, err)

			result, err := loaded.Run(ctx)
			require.Error(t, err)
			require.Nil(t, result)
		})
	}

	t.Run("s3_object_exists without object_key", func(t *testing.T) {
		loaded, err := testsuite.LoadFromBytes(ctx, []byte(`---
name: "S3 missing object key"
test_cases:
  - name: "missing object key"
    test_type: s3_object_exists
    endpoint: https://s3.example.com
    bucket: my-bucket
`))
		require.NoError(t, err)

		result, err := loaded.Run(ctx)
		require.Error(t, err)
		require.Nil(t, result)
	})
}
