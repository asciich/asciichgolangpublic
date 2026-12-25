package commandexecutors3

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Prints "yes" if the object exists, "no" if it does not exist and "error: ..." otherwise.
const objectExistsScript = `out=$(aws --endpoint-url "$1" s3api head-object --bucket "$2" --key "$3" 2>&1) && echo yes || { case "$out" in *"(404)"*|*"Not Found"*|*NoSuchKey*) echo no ;; *) printf 'error: %s\n' "$out" ;; esac; }`

// Checks if the object exists using the aws CLI of the host the command executor runs on.
//
// As for the native implementation an object in a nonexistent bucket is reported as not existing.
func ObjectExists(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, endpointUrl string, bucketName string, objectKey string) (bool, error) {
	if commandExecutor == nil {
		return false, tracederrors.TracedErrorNil("commandExecutor")
	}

	if endpointUrl == "" {
		return false, tracederrors.TracedErrorEmptyString("endpointUrl")
	}

	if bucketName == "" {
		return false, tracederrors.TracedErrorEmptyString("bucketName")
	}

	if objectKey == "" {
		return false, tracederrors.TracedErrorEmptyString("objectKey")
	}

	logging.LogInfoByCtxf(ctx, "Check if S3 object '%s' exists in bucket '%s' using the aws CLI started.", objectKey, bucketName)

	const operation = "Check if S3 object exists using the aws CLI"

	stdout, err := runShellScript(ctx, commandExecutor, objectExistsScript, endpointUrl, bucketName, objectKey)
	if err != nil {
		return false, err
	}

	err = checkOutputForError(operation, stdout)
	if err != nil {
		return false, err
	}

	var exists bool
	switch stdout {
	case "yes":
		exists = true
	case "no":
		exists = false
	default:
		return false, unexpectedOutputError(operation, stdout)
	}

	if exists {
		logging.LogInfoByCtxf(ctx, "S3 object '%s' exists in bucket '%s'.", objectKey, bucketName)
	} else {
		logging.LogInfoByCtxf(ctx, "S3 object '%s' does not exist in bucket '%s'.", objectKey, bucketName)
	}

	logging.LogInfoByCtxf(ctx, "Check if S3 object '%s' exists in bucket '%s' using the aws CLI finished.", objectKey, bucketName)

	return exists, nil
}
