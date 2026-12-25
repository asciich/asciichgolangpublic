# S3

Contains S3 storage related implementations.

Currently the following implementations are available:

- [nativeminioclient](nativeminioclient/): Native minio client implementation.
- [commandexecutors3](commandexecutors3/): S3 operations using the `aws` CLI and a command executor (e.g. for remote hosts).
- [googlestorage](googlestorage/): Google Cloud Storage buckets, which offer an S3 compatible API.

## Specifications

For specifications see [s3.spec.md](s3.spec.md)
