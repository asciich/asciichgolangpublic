package commandexecutors3

import (
	"context"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Prints "ok: <upload id>" on success and "error: ..." otherwise.
const createMultipartUploadScript = `out=$(aws --endpoint-url "$1" s3api create-multipart-upload --bucket "$2" --key "$3" --query UploadId --output text 2>&1) && printf 'ok: %s\n' "$out" || printf 'error: %s\n' "$out"`

// Prints "aborted" on success, "absent" if the upload does not exist and "error: ..." otherwise.
const abortMultipartUploadScript = `out=$(aws --endpoint-url "$1" s3api abort-multipart-upload --bucket "$2" --key "$3" --upload-id "$4" 2>&1) && echo aborted || { case "$out" in *NoSuchUpload*) echo absent ;; *) printf 'error: %s\n' "$out" ;; esac; }`

// Starts a multipart upload using the aws CLI of the host the command executor runs on and returns the upload ID.
//
// Every call starts a new, independent multipart upload.
// Therefore this function is not idempotent by nature of the S3 API.
// Use AbortMultipartUpload to remove an upload which is not needed anymore.
func CreateMultipartUpload(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, endpointUrl string, bucketName string, objectKey string) (string, error) {
	if commandExecutor == nil {
		return "", tracederrors.TracedErrorNil("commandExecutor")
	}

	if endpointUrl == "" {
		return "", tracederrors.TracedErrorEmptyString("endpointUrl")
	}

	if bucketName == "" {
		return "", tracederrors.TracedErrorEmptyString("bucketName")
	}

	if objectKey == "" {
		return "", tracederrors.TracedErrorEmptyString("objectKey")
	}

	logging.LogInfoByCtxf(ctx, "Create multipart upload for S3 object '%s' in bucket '%s' using the aws CLI started.", objectKey, bucketName)

	const operation = "Create multipart upload using the aws CLI"

	stdout, err := runShellScript(ctx, commandExecutor, createMultipartUploadScript, endpointUrl, bucketName, objectKey)
	if err != nil {
		return "", err
	}

	err = checkOutputForError(operation, stdout)
	if err != nil {
		return "", err
	}

	if !strings.HasPrefix(stdout, outputPrefixOk) {
		return "", unexpectedOutputError(operation, stdout)
	}

	uploadId := strings.TrimSpace(strings.TrimPrefix(stdout, outputPrefixOk))
	if uploadId == "" || uploadId == "None" {
		return "", tracederrors.TracedErrorf("%s returned no upload ID.", operation)
	}

	logging.LogChangedByCtxf(ctx, "Created multipart upload '%s' for S3 object '%s' in bucket '%s'.", uploadId, objectKey, bucketName)

	logging.LogInfoByCtxf(ctx, "Create multipart upload for S3 object '%s' in bucket '%s' using the aws CLI finished.", objectKey, bucketName)

	return uploadId, nil
}

// Aborts the multipart upload using the aws CLI of the host the command executor runs on.
//
// If the multipart upload is already absent nothing is changed.
func AbortMultipartUpload(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, endpointUrl string, bucketName string, objectKey string, uploadId string) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	if endpointUrl == "" {
		return tracederrors.TracedErrorEmptyString("endpointUrl")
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

	logging.LogInfoByCtxf(ctx, "Abort multipart upload '%s' of S3 object '%s' in bucket '%s' using the aws CLI started.", uploadId, objectKey, bucketName)

	const operation = "Abort multipart upload using the aws CLI"

	stdout, err := runShellScript(ctx, commandExecutor, abortMultipartUploadScript, endpointUrl, bucketName, objectKey, uploadId)
	if err != nil {
		return err
	}

	err = checkOutputForError(operation, stdout)
	if err != nil {
		return err
	}

	switch stdout {
	case "aborted":
		logging.LogChangedByCtxf(ctx, "Aborted multipart upload '%s' of S3 object '%s' in bucket '%s'.", uploadId, objectKey, bucketName)
	case "absent":
		logging.LogInfoByCtxf(ctx, "Multipart upload '%s' of S3 object '%s' in bucket '%s' is already absent. Skip abort.", uploadId, objectKey, bucketName)
	default:
		return unexpectedOutputError(operation, stdout)
	}

	logging.LogInfoByCtxf(ctx, "Abort multipart upload '%s' of S3 object '%s' in bucket '%s' using the aws CLI finished.", uploadId, objectKey, bucketName)

	return nil
}
