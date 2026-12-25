# nativeminioclient

This implementation can be used to manage Minio installations as well as working with the data stored in it.

The counterpart executing the same checks with the `aws` CLI using a command executor (e.g. over SSH) is [commandexecutors3](../commandexecutors3/README.md).

## Credentials

The `New...FromEnvVars` functions read the credentials from the env vars `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`, the same env vars the `aws` CLI uses.
The legacy env var `AWS_ACCESS_KEY` is still accepted if `AWS_ACCESS_KEY_ID` is not set.

## Examples

* Buckets:
    * [Create, delete and list buckets](example_createanddelete_buckets_test.go)
    * [List objects](example_list_objects_test.go)
* Objects:
    * [Create and delete objects](example_createanddelete_objects_test.go)
    * [Upload and download S3 objects as files](example_uploadanddownload_file_test.go)
    * [Download a S3 object using from a public bucket using the weburl](example_uploadanddownload_file_withurlfrompublicbucket_test.go)
* Server Management:
    * [Get server information](Example_GetServerInfo_test.go)
    * [Check server online status](Example_CheckServerOnlineStatus_test.go)
    * [Check disk status](Example_CheckDiskStatus_test.go)
    * [Check cluster health](Example_CheckClusterHealth_test.go)

The multipart upload functions (`CreateMultipartUpload`, `AbortMultipartUpload`) are demonstrated by the [testsuite example](../../../testutils/testsuite/Example_S3CreateMultipartUpload_test.go).

## Specifications

For specifications see [nativeminioclient.spec.md](nativeminioclient.spec.md)
