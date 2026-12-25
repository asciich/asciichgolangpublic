package nativeminioclient

import (
	"context"

	"github.com/minio/minio-go/v7"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Starts a multipart upload for the given object and returns the upload ID.
//
// Every call starts a new, independent multipart upload.
// Therefore this function is not idempotent by nature of the S3 API.
// Use AbortMultipartUpload to remove an upload which is not needed anymore.
func CreateMultipartUpload(ctx context.Context, client *minio.Client, bucketName string, objectKey string) (string, error) {
	if client == nil {
		return "", tracederrors.TracedErrorNil("client")
	}

	if bucketName == "" {
		return "", tracederrors.TracedErrorEmptyString("bucketName")
	}

	if objectKey == "" {
		return "", tracederrors.TracedErrorEmptyString("objectKey")
	}

	logging.LogInfoByCtxf(ctx, "Create multipart upload for S3 object '%s' in bucket '%s' started.", objectKey, bucketName)

	core := &minio.Core{Client: client}

	uploadId, err := core.NewMultipartUpload(ctx, bucketName, objectKey, minio.PutObjectOptions{})
	if err != nil {
		return "", tracederrors.TracedErrorf("Failed to create multipart upload for S3 object '%s' in bucket '%s': %w", objectKey, bucketName, err)
	}

	if uploadId == "" {
		return "", tracederrors.TracedErrorf("Multipart upload for S3 object '%s' in bucket '%s' was created but the upload ID is empty.", objectKey, bucketName)
	}

	logging.LogChangedByCtxf(ctx, "Created multipart upload '%s' for S3 object '%s' in bucket '%s'.", uploadId, objectKey, bucketName)

	logging.LogInfoByCtxf(ctx, "Create multipart upload for S3 object '%s' in bucket '%s' finished.", objectKey, bucketName)

	return uploadId, nil
}

// Aborts the multipart upload with the given upload ID.
//
// If the multipart upload is already absent nothing is changed.
func AbortMultipartUpload(ctx context.Context, client *minio.Client, bucketName string, objectKey string, uploadId string) error {
	if client == nil {
		return tracederrors.TracedErrorNil("client")
	}

	if bucketName == "" {
		return tracederrors.TracedErrorEmptyString("bucketName")
	}

	if objectKey == "" {
		return tracederrors.TracedErrorEmptyString("objectKey")
	}

	if uploadId == "" {
		return tracederrors.TracedErrorEmptyString("uploadId")
	}

	logging.LogInfoByCtxf(ctx, "Abort multipart upload '%s' of S3 object '%s' in bucket '%s' started.", uploadId, objectKey, bucketName)

	core := &minio.Core{Client: client}

	aborted := true
	err := core.AbortMultipartUpload(ctx, bucketName, objectKey, uploadId)
	if err != nil {
		errResponse := minio.ToErrorResponse(err)
		if errResponse.Code == "NoSuchUpload" {
			aborted = false
		} else {
			return tracederrors.TracedErrorf("Failed to abort multipart upload '%s' of S3 object '%s' in bucket '%s': %w", uploadId, objectKey, bucketName, err)
		}
	}

	if aborted {
		logging.LogChangedByCtxf(ctx, "Aborted multipart upload '%s' of S3 object '%s' in bucket '%s'.", uploadId, objectKey, bucketName)
	} else {
		logging.LogInfoByCtxf(ctx, "Multipart upload '%s' of S3 object '%s' in bucket '%s' is already absent. Skip abort.", uploadId, objectKey, bucketName)
	}

	logging.LogInfoByCtxf(ctx, "Abort multipart upload '%s' of S3 object '%s' in bucket '%s' finished.", uploadId, objectKey, bucketName)

	return nil
}
