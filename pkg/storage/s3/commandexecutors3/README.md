# commandexecutors3

S3 operations implemented using the `aws` CLI and a command executor. This way the operations can be performed on remote hosts, e.g. over SSH.

This is the counterpart of [nativeminioclient](../nativeminioclient/README.md) which is used on localhost.

Available functions:

- `BucketExists`: `aws s3api head-bucket`
- `ObjectExists`: `aws s3api head-object`
- `CreateMultipartUpload`: `aws s3api create-multipart-upload`
- `AbortMultipartUpload`: `aws s3api abort-multipart-upload`

## Requirements on the host

- The `aws` CLI has to be installed.
- The credentials are read by the `aws` CLI from the env vars `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY` of the host the command executor runs on.

## Usage

The functions are used by the `s3_*` test types of the [testsuite](../../../testutils/testsuite/README.md).
