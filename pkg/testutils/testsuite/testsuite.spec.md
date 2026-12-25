# testsuite specifications

These are the specifications for the [`testsuite` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- Prefer the more specific implementation. Instead of using the more generic `CreateObject` use `Create<TypeName>` like `CreateSecret`.

### TestCases

- Each test case is defined in the YAML configuration under `test_cases`.
- Every test case must have the following common fields:
    - `name`: A unique, descriptive name for the test case.
    - `test_type`: The type of test to execute.
    - `description`: A human-readable description of what the test validates.
    - `runbook_links`: A single string or a list of multiple strings containing URLs to the runbook to follow if the test fails. This Link must be shown when the testcase failed as part of the error message to help the user to investigate. If no runbook_links are set show a message there are no runbook_links set.
    - `hints_for_investigation`: An optional single string containing hints for the user to investigate if the test fails. This must be shown when the testcase failed as part of the error message to help the user to investigate. If no hints_for_investigation are set show a message there are no hints_for_investigation set.
- If SSH configuration is provided at the suite level (`ssh_host`, `ssh_user`, etc.), command-based tests execute on the remote host via SSH.

#### Available Test Types

##### `command`
- Executes a shell command locally or via SSH (if SSH is configured).
- Required fields:
    - `command`: The shell command to execute.
- The test passes if the command exits with code 0.

##### `bash`
- Runs a one-liner or a multi line script explicitly in bash, locally or via SSH (if SSH is configured).
    - In contrast to `command` the line is not split into arguments. Bash features like pipes, `&&`, `$(...)` and `[[ ... ]]` can be used.
- Required fields (exactly one of them):
    - `command`: A bash one-liner.
    - `script`: A multi line bash script.
    - Setting both or none of them is a configuration error. Whitespace only values count as not set.
- Implementation:
    - On localhost the `commandexecutorbashoo` is used.
    - Otherwise bash is started explicitly (`bash -c <script>`) using the command executor of the test suite (e.g. SSH jumphost). `bash` has to be installed on the remote host.
- The test passes if bash exits with code 0.
- If the test fails the message contains the exit code and the (truncated) stdout and stderr.

##### `http_request`
- Sends a HTTP request and checks the status code of the response.
- Required fields:
    - `url`: The URL to request. It is validated using the `urlsutils` package.
- Optional fields:
    - `method`: The HTTP method like `get` or `post`. It is case-insensitive. Defaults to `get`.
    - `allowed_exit_codes`: A list of HTTP status codes which are accepted as success. Every entry must be between 100 and 599. Defaults to `[200]`.
        - The field is named `allowed_exit_codes` for consistency with the `command` test type. It contains HTTP status codes, not process exit codes.
- Implementation:
    - On localhost the `httpnativeclientoo` is used.
    - Otherwise the `httpcommandexecutorclientoo` is used with the command executor of the test suite (e.g. SSH jumphost). The request is then sent by `curl` on the remote host.
- The test passes if the request was performed and the status code of the response is in `allowed_exit_codes`.
- The test fails with a distinct, descriptive error message for each of these cases:
    - The request could not be performed (e.g. connection refused, DNS or TLS error). The message contains the reason.
    - The status code is not in `allowed_exit_codes`. The message contains the actual status code and the allowed status codes.

##### `kind_cluster_exists`
- Checks whether a kind (Kubernetes IN Docker) cluster exists by name.
- Required fields:
    - `cluster`: The name of the kind cluster to check.
- The test passes if the kind cluster exists (i.e., appears in `kind get clusters` output).

##### `kubernetes_namespace_exists`
- Checks whether a Kubernetes namespace exists in the specified cluster.
- Required fields:
    - `namespace`: The namespace name to check.
    - `cluster`: The Kubernetes cluster context name.
- The test passes if the namespace exists.

##### `kubernetes_pod_exists`
- Checks whether a Kubernetes pod exists in the specified namespace and cluster.
- Required fields:
    - `resource_name`: The pod name.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
- The test passes if the pod exists.

##### `kubernetes_replicaset_exists`
- Checks whether a Kubernetes ReplicaSet exists in the specified namespace and cluster.
- Required fields:
    - `resource_name`: The ReplicaSet name.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
- The test passes if the ReplicaSet exists.

##### `kubernetes_configmap_exists`
- Checks whether a Kubernetes ConfigMap exists in the specified namespace and cluster.
- Required fields:
    - `resource_name`: The ConfigMap name.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
- The test passes if the ConfigMap exists.

##### `kubernetes_configmap_yamlvalue_equal`
- Checks whether a value inside a YAML document stored in a Kubernetes ConfigMap equals an expected value.
- Required fields:
    - `resource_name`: The ConfigMap name.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
    - `configmap_key`: The key within the ConfigMap `data` that holds the YAML document.
    - `yaml_path`: The path to the value inside the YAML document, in dot notation. Array elements are addressed by index (e.g. `server.listeners[0].port`).
    - `expected_value`: The value the YAML path is expected to resolve to.
- The test passes if the ConfigMap exists, the key exists, its content is valid YAML, the path resolves to a value, and that value equals `expected_value`.
- Comparison rules:
    - Scalar values (string, number, boolean) are compared by their string representation. For example, `8080` equals `"8080"`.
    - Maps and lists are compared structurally, so key order in maps is irrelevant.
    - Leading and trailing whitespace is not trimmed.
- The test fails with a distinct, descriptive error message for each of these cases:
    - The ConfigMap does not exist.
    - `configmap_key` is not present in the ConfigMap.
    - The content of the key is not valid YAML.
    - `yaml_path` does not resolve to a value.
    - The actual value differs from `expected_value`. The message must contain both the expected and the actual value.

##### `kubernetes_secret_exists`
- Checks whether a Kubernetes Secret exists in the specified namespace and cluster.
- Required fields:
    - `resource_name`: The Secret name.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
- The test passes if the Secret exists.

##### `kubernetes_deployment_exists`
- Checks whether a Kubernetes Deployment exists in the specified namespace and cluster.
- Required fields:
    - `resource_name`: The Deployment name.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
- The test passes if the Deployment exists.

##### `kubernetes_cronjob_exists`
- Checks whether a Kubernetes CronJob exists in the specified namespace and cluster.
- Required fields:
    - `resource_name`: The CronJob name.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
- The test passes if the CronJob exists.

##### `kubernetes_validate_ssh_key_in_secret`
- Validates that an SSH private key stored in a Kubernetes Secret can successfully authenticate against a target host.
- Required fields:
    - `resource_name`: The Secret name containing the SSH private key.
    - `secret_key`: The key within the Secret data that holds the private key.
    - `namespace`: The namespace to look in.
    - `cluster`: The Kubernetes cluster context name.
    - `target_host`: The SSH host to authenticate against.
    - `target_user`: The SSH user to authenticate as.
    - `target_port`: The SSH port on the target host.
- The test passes if SSH authentication succeeds using the key from the Secret.

##### `tcp_port_open`
- Checks whether a TCP port is reachable on a given host.
- Required fields:
    - `host`: The target hostname or IP address.
    - `port`: The TCP port number to check.
- The test passes if a TCP connection can be established.

##### S3 test types (`s3_bucket_exists`, `s3_object_exists`, `s3_create_multipart_upload`)
- Common behavior of all S3 test types:
    - The credentials are read from the env vars `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`. The legacy env var `AWS_ACCESS_KEY` is accepted as fallback if `AWS_ACCESS_KEY_ID` is not set.
    - The credentials are never part of the test suite configuration.
    - `endpoint` is parsed using the `urlsutils` package. A missing scheme defaults to `https`. The scheme decides if TLS is used.
        - Messages use the redacted URL to not leak userinfo.
    - Implementation:
        - On localhost the `nativeminioclient` is used. The env vars have to be set on the machine running the test suite.
        - Otherwise the `commandexecutors3` package is used with the command executor of the test suite (e.g. SSH jumphost). The `aws` CLI and the env vars have to be available on the remote host.
    - Missing required fields are a configuration error and abort the test suite.
    - Errors returned by the S3 service or the client (e.g. access denied, connection refused) fail the test case. The message contains the reason. They do not abort the test suite.

##### `s3_bucket_exists`
- Checks whether a S3 bucket exists and is accessible with the given credentials.
- Required fields:
    - `endpoint`: The URL of the S3 endpoint.
    - `bucket`: The name of the bucket.
- The test passes if the bucket exists.

##### `s3_object_exists`
- Checks whether a S3 object exists.
- Required fields:
    - `endpoint`: The URL of the S3 endpoint.
    - `bucket`: The name of the bucket.
    - `object_key`: The key of the object.
- The test passes if the object exists. An object in a nonexistent bucket is reported as not existing.

##### `s3_create_multipart_upload`
- Checks whether a multipart upload can be created, which verifies the write permissions of the credentials.
- Required fields:
    - `endpoint`: The URL of the S3 endpoint.
    - `bucket`: The name of the bucket.
    - `object_key`: The key of the object the multipart upload is created for.
- The multipart upload is aborted directly after creation to not leave an incomplete upload behind. If the abort fails the test fails.
- The test passes if the multipart upload was created and aborted.

## Testing

- Being able to run tests on jumphosts is mandatory for this package. Therefore, every `Example_*_test.go` must contain multiple examples:
    - The simple one, testing only on localhost, comes first.
    - The SSH one, demonstrating execution on a jumphost. Refer to `testsuite_ssh_test.go` as a reference for setting up a jumphost-like pod for testing.
        - In both cases, use the `LogRecorder` to capture logs and verify:
            - No SSH commands were used during test execution when testing on localhost.
            - SSH commands were used during test execution when testing on an SSH jumphost.
    - Exception: The `Example_S3*_test.go` only contain the localhost example for now.
        - The S3 test types need the `aws` CLI and the credential env vars on the jumphost. The jumphost pod created by `SetupSSHServerInKind` does not provide them and installing tools in containers is avoided (see [AGENTS.md](/AGENTS.md)).
        - The `commandexecutors3` package has to be tested using a container image which already includes the `aws` CLI. Once `SetupSSHServerInKind` uses such an image the SSH examples have to be added and this exception removed.
- For tests requiring a jumphost emulation a SSH server is started inside the kind cluster:
    - The `SetupSSHServerInKind` sets up the SSH server pod and ensures the needed tools are installed.
        - `kubectl` is a mandatory tool and has to be available in the default `PATH` when logged in via SSH.
        - The kubeconfig inside the SSH pod must use the cluster name as the context name to match test expectations.
        - `SetupSSHServerInKind` must verify kubectl installation by running `kubectl version --client` and logging the output.
    - The `TestSetupSSHServerInKind` ensures this procedure works. Make sure it validates the `kubectl` is available and executable in the SSH server pod after the setup as this is needed to run kubernetes related tests.
        - Do not perform the `kubectl` installation in `TestSetupSSHServerInKind`, as it is part of `SetupSSHServerInKind`
        - Validate kubectl by running `kubectl get ns` and verifying the output contains the expected namespace.
    - `KinD` related tests can't run over SSH as the pod in the cluster does not see the docker socket nor anything else to check for `KinD` functionality.
- S3 related tests start a MinIO server in a container using `StartMinioForTest` (see `s3_setup_test.go`), which also sets the credential env vars for the test.

## Documentation

- The [README.md](README.md) must contain a section `Example Configuration`:
    - An example entry per available testcase must be present.
    - The testsuite configuration must show all available configuration fields.
- Besides the list of all available `Example_*_test.go` there is no need to document the test setup further in the [README.md](README.md).
    - All `Example_*_test.go` packages must link to the corresponding go file.
