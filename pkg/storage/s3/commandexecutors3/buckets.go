package commandexecutors3

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// Prints "yes" if the bucket exists, "no" if it does not exist and "error: ..." otherwise.
const bucketExistsScript = `out=$(aws --endpoint-url "$1" s3api head-bucket --bucket "$2" 2>&1) && echo yes || { case "$out" in *"(404)"*|*"Not Found"*|*NoSuchBucket*) echo no ;; *) printf 'error: %s\n' "$out" ;; esac; }`

// Checks if the bucket exists using the aws CLI of the host the command executor runs on.
//
// The credentials are taken by the aws CLI from the env vars AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY
// of the host the command executor runs on.
func BucketExists(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, endpointUrl string, bucketName string) (bool, error) {
	if commandExecutor == nil {
		return false, tracederrors.TracedErrorNil("commandExecutor")
	}

	if endpointUrl == "" {
		return false, tracederrors.TracedErrorEmptyString("endpointUrl")
	}

	if bucketName == "" {
		return false, tracederrors.TracedErrorEmptyString("bucketName")
	}

	logging.LogInfoByCtxf(ctx, "Check if S3 bucket '%s' exists using the aws CLI started.", bucketName)

	const operation = "Check if S3 bucket exists using the aws CLI"

	stdout, err := runShellScript(ctx, commandExecutor, bucketExistsScript, endpointUrl, bucketName)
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
		logging.LogInfoByCtxf(ctx, "S3 bucket '%s' exists.", bucketName)
	} else {
		logging.LogInfoByCtxf(ctx, "S3 bucket '%s' does not exist.", bucketName)
	}

	logging.LogInfoByCtxf(ctx, "Check if S3 bucket '%s' exists using the aws CLI finished.", bucketName)

	return exists, nil
}
