# testsuite package

Provides a simple way to declare test suites and run them.

## Example Configuration

Here's a complete example showing all available test types including SSH:

```yaml
---
name: "Complete test suite example"
ssh_host: "localhost"                          # Optional: SSH host for remote execution
ssh_user: "root"                               # Optional: SSH user
ssh_port: 22222                                # Optional: SSH port (default: 22)
ssh_skip_host_validation: true                 # Optional: Skip SSH host key validation (for testing)
ssh_private_key_file: "/path/to/private/key"   # Optional: Path to SSH private key file
test_cases:
  # Command test - run any shell command (locally or via SSH if configured)
  - name: "Test echo command"
    test_type: command
    command: echo hello world
    description: "Check if echo command works"
    runbook_links:
      - "https://runbooks.example.com/command-tests"
    hints_for_investigation: "Check if the shell is available and PATH is set correctly."

  # Command test - run on remote SSH server
  - name: "Test curl google"
    test_type: command
    command: curl --fail https://google.com
    description: "Check if we can reach Google using curl"
    runbook_links: "https://runbooks.example.com/network-tests"
    hints_for_investigation: "Verify network connectivity and DNS resolution."

  # Bash test - run a one-liner explicitly in bash (pipes, &&, $(...) and other bash features work)
  - name: "Test bash one-liner"
    test_type: bash
    command: echo hello world | grep -q "hello world"
    description: "Check that the bash one-liner exits with code 0"
    runbook_links: "https://runbooks.example.com/bash-tests"
    hints_for_investigation: "Run the one-liner manually in bash and check the output."

  # Bash test - run a multi line script in bash. Use either 'command' or 'script', not both.
  - name: "Test bash script"
    test_type: bash
    script: |
      set -euo pipefail

      GREETING="hello"
      echo "${GREETING} world" | grep -q "hello world"
    description: "Check that the bash script exits with code 0"
    runbook_links: "https://runbooks.example.com/bash-tests"
    hints_for_investigation: "Run the script manually in bash and check the output."

  # HTTP request test - send a HTTP request and check the status code of the response
  - name: "Test HTTP request"
    test_type: http_request
    url: https://www.google.com
    method: get                                # Optional: defaults to get
    allowed_exit_codes:                        # Optional: allowed HTTP status codes, defaults to [200]
      - 200
      - 403
    description: "Check if Google answers with an allowed HTTP status code"
    runbook_links: "https://runbooks.example.com/http-tests"
    hints_for_investigation: "Check DNS, firewall rules and the web server."

  # Kind cluster exists test - check if a kind cluster exists by name
  - name: "Test kind cluster exists"
    test_type: kind_cluster_exists
    cluster: kind-asciichgolangpublic
    description: "Check if the kind cluster exists"
    runbook_links:
      - "https://runbooks.example.com/kind-cluster"
      - "https://kind.sigs.k8s.io/docs/user/quick-start/"
    hints_for_investigation: "Run 'kind get clusters' to list available clusters."

  # TCP port open test - check if a port is open on a host
  - name: "Test HTTPS port open"
    test_type: tcp_port_open
    port: 443
    host: google.com
    description: "Check if the HTTPS port 443 is open on google.com"
    runbook_links: "https://runbooks.example.com/network-ports"
    hints_for_investigation: "Check firewall rules and network policies."

  # Kubernetes namespace exists test
  - name: "Test default namespace exists"
    test_type: kubernetes_namespace_exists
    namespace: default
    cluster: kind-asciichgolangpublic
    description: "Check if the default namespace exists"
    runbook_links: "https://runbooks.example.com/kubernetes-namespaces"
    hints_for_investigation: "Run 'kubectl get namespaces' to list all namespaces."

  # Kubernetes pod exists test
  - name: "Test pod exists"
    test_type: kubernetes_pod_exists
    resource_name: my-pod
    namespace: default
    cluster: kind-asciichgolangpublic
    description: "Check if a specific pod exists"
    runbook_links: "https://runbooks.example.com/kubernetes-pods"
    hints_for_investigation: "Run 'kubectl get pods -n default' to list pods in the namespace."

  # Kubernetes ReplicaSet exists test
  - name: "Test replicaSet exists"
    test_type: kubernetes_replicaset_exists
    resource_name: my-replicaset
    namespace: default
    cluster: kind-asciichgolangpublic
    description: "Check if a specific ReplicaSet exists"
    runbook_links: "https://runbooks.example.com/kubernetes-replicasets"
    hints_for_investigation: "Run 'kubectl get replicasets -n default' to list ReplicaSets."

  # Kubernetes ConfigMap exists test
  - name: "Test configMap exists"
    test_type: kubernetes_configmap_exists
    resource_name: my-configmap
    namespace: default
    cluster: kind-asciichgolangpublic
    description: "Check if a specific ConfigMap exists"
    runbook_links: "https://runbooks.example.com/kubernetes-configmaps"
    hints_for_investigation: "Run 'kubectl get configmaps -n default' to list ConfigMaps."

  # Kubernetes ConfigMap yaml value equal test - check a value inside a yaml document stored in a ConfigMap
  - name: "Test configmap yaml value equals expected value"
    test_type: kubernetes_configmap_yamlvalue_equal
    resource_name: my-configmap
    namespace: default
    cluster: kind-asciichgolangpublic
    configmap_key: values.yaml
    yaml_path: server.listeners[0].port
    expected_value: 8080
    description: "Check that the first listener port inside the yaml document equals the expected value"
    runbook_links: "https://runbooks.example.com/kubernetes-configmaps"
    hints_for_investigation: "Run 'kubectl get configmap my-configmap -n default -o yaml' to check the yaml document in key 'values.yaml'."

  # Kubernetes Secret exists test
  - name: "Test secret exists"
    test_type: kubernetes_secret_exists
    resource_name: my-secret
    namespace: default
    cluster: kind-asciichgolangpublic
    description: "Check if a specific Secret exists"
    runbook_links: "https://runbooks.example.com/kubernetes-secrets"
    hints_for_investigation: "Run 'kubectl get secrets -n default' to list Secrets."

  # Kubernetes Deployment exists test
  - name: "Test deployment exists"
    test_type: kubernetes_deployment_exists
    resource_name: my-deployment
    namespace: default
    cluster: kind-asciichgolangpublic
    description: "Check if a specific Deployment exists"
    runbook_links: "https://runbooks.example.com/kubernetes-deployments"
    hints_for_investigation: "Run 'kubectl get deployments -n default' to list Deployments."

  # Kubernetes CronJob exists test
  - name: "Test cronJob exists"
    test_type: kubernetes_cronjob_exists
    resource_name: my-cronjob
    namespace: default
    cluster: kind-asciichgolangpublic
    description: "Check if a specific CronJob exists"
    runbook_links: "https://runbooks.example.com/kubernetes-cronjobs"
    hints_for_investigation: "Run 'kubectl get cronjobs -n default' to list CronJobs."

  # Kubernetes validate SSH key in secret test - validate that an SSH private key stored in a secret can authenticate
  - name: "Test SSH key validation succeeds"
    test_type: kubernetes_validate_ssh_key_in_secret
    resource_name: ssh-private-key-secret
    secret_key: id_ed25519
    namespace: default
    cluster: kind-asciichgolangpublic
    target_host: ssh-server.default.svc.cluster.local
    target_user: testuser
    target_port: 22
    description: "Check that a valid SSH key in a secret can authenticate"
    runbook_links: "https://runbooks.example.com/kubernetes-ssh-validation"
    hints_for_investigation: "Verify the SSH key in the secret matches the authorized_keys on the target host."

  # S3 bucket exists test - the credentials are read from the env vars AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY
  - name: "Test registry bucket exists"
    test_type: s3_bucket_exists
    endpoint: https://s3.example.com             # A missing scheme defaults to https
    bucket: registry-bucket
    description: "Check that the registry bucket exists and the credentials are allowed to access it"
    runbook_links: "https://runbooks.example.com/s3"
    hints_for_investigation: "Run 'aws --endpoint-url https://s3.example.com s3 ls s3://registry-bucket/' to check the access."

  # S3 object exists test
  - name: "Test S3 object exists"
    test_type: s3_object_exists
    endpoint: https://s3.example.com
    bucket: registry-bucket
    object_key: _perm_test
    description: "Check that the object exists in the bucket"
    runbook_links: "https://runbooks.example.com/s3"
    hints_for_investigation: "Run 'aws --endpoint-url https://s3.example.com s3api head-object --bucket registry-bucket --key _perm_test'."

  # S3 create multipart upload test - creates a multipart upload and aborts it again
  - name: "Test S3 multipart upload can be created"
    test_type: s3_create_multipart_upload
    endpoint: https://s3.example.com
    bucket: registry-bucket
    object_key: _perm_test2
    description: "Check that the credentials are allowed to create a multipart upload"
    runbook_links: "https://runbooks.example.com/s3"
    hints_for_investigation: "Run 'aws --endpoint-url https://s3.example.com s3api create-multipart-upload --bucket registry-bucket --key _perm_test2'."
```

## Supported test types

| `test_type` | Description | Type-specific fields |
|---|---|---|
| `command` | Run a shell command (locally, or via SSH if `ssh_*` is configured) | `command` |
| `bash` | Run a one-liner or a multi line script explicitly in bash (locally, or via SSH if `ssh_*` is configured) | `command` or `script` (exactly one) |
| `http_request` | Send a HTTP request and check that the status code of the response is allowed | `url`, optional `method` (default `get`), optional `allowed_exit_codes` (default `[200]`) |
| `tcp_port_open` | Check that a TCP port is open on a host | `host`, `port` |
| `kind_cluster_exists` | Check that a kind cluster exists | `cluster` |
| `kubernetes_namespace_exists` | Check that a namespace exists | `cluster`, `namespace` |
| `kubernetes_pod_exists` | Check that a Pod exists | `cluster`, `namespace`, `resource_name` |
| `kubernetes_replicaset_exists` | Check that a ReplicaSet exists | `cluster`, `namespace`, `resource_name` |
| `kubernetes_deployment_exists` | Check that a Deployment exists | `cluster`, `namespace`, `resource_name` |
| `kubernetes_cronjob_exists` | Check that a CronJob exists | `cluster`, `namespace`, `resource_name` |
| `kubernetes_configmap_exists` | Check that a ConfigMap exists | `cluster`, `namespace`, `resource_name` |
| `kubernetes_configmap_yamlvalue_equal` | Check that a value at a YAML path inside a ConfigMap key equals the expected value | `cluster`, `namespace`, `resource_name`, `configmap_key`, `yaml_path`, `expected_value` |
| `kubernetes_secret_exists` | Check that a Secret exists | `cluster`, `namespace`, `resource_name` |
| `kubernetes_validate_ssh_key_in_secret` | Check that an SSH private key stored in a Secret can authenticate against a target host | `cluster`, `namespace`, `resource_name`, `secret_key`, `target_host`, `target_user`, `target_port` |
| `s3_bucket_exists` | Check that a S3 bucket exists and is accessible with the given credentials | `endpoint`, `bucket` |
| `s3_object_exists` | Check that a S3 object exists | `endpoint`, `bucket`, `object_key` |
| `s3_create_multipart_upload` | Check that a multipart upload can be created. The upload is aborted again. | `endpoint`, `bucket`, `object_key` |

### S3 test types

- The credentials are read from the env vars `AWS_ACCESS_KEY_ID` and `AWS_SECRET_ACCESS_KEY`, the same env vars the `aws` CLI uses. The legacy env var `AWS_ACCESS_KEY` is accepted if `AWS_ACCESS_KEY_ID` is not set.
- On localhost the native implementation of [nativeminioclient](../../storage/s3/nativeminioclient/README.md) is used. The env vars have to be set on the machine running the test suite.
- Over SSH the `aws` CLI on the jumphost is used, see [commandexecutors3](../../storage/s3/commandexecutors3/README.md). The `aws` CLI and the env vars have to be available on the jumphost.
- `endpoint` is a URL. A missing scheme defaults to `https`.

### Common fields (all test types)

| Field | Required | Description |
|---|---|---|
| `name` | yes | Human-readable name of the test case |
| `test_type` | yes | One of the test types listed above |
| `description` | recommended | What the test verifies |
| `runbook_links` | optional | A single URL or a list of URLs |
| `hints_for_investigation` | optional | Hints shown when the test fails |

### Suite-level SSH fields (optional)

| Field | Description |
|---|---|
| `ssh_host`, `ssh_user` | Target for remote execution |
| `ssh_port` | SSH port (default: `22`) |
| `ssh_private_key_file` | Path to the SSH private key file |
| `ssh_skip_host_validation` | Skip SSH host key validation (for testing only) |

## Example Tests

The following example test files demonstrate the usage of the testsuite package:

- [`Example_TestGoogleReachable_test.go`](Example_TestGoogleReachable_test.go) - TCP port open and command tests
- [`Example_Bash_test.go`](Example_Bash_test.go) - Bash one-liner and script tests
- [`Example_HttpRequest_test.go`](Example_HttpRequest_test.go) - HTTP request tests
- [`Example_KindClusterExists_test.go`](Example_KindClusterExists_test.go) - Kind cluster existence tests
- [`Example_KubernetesNamespaceExists_test.go`](Example_KubernetesNamespaceExists_test.go) - Kubernetes namespace existence tests
- [`Example_KubernetesPodExists_test.go`](Example_KubernetesPodExists_test.go) - Kubernetes pod existence tests
- [`Example_KubernetesReplicaSetExists_test.go`](Example_KubernetesReplicaSetExists_test.go) - Kubernetes ReplicaSet existence tests
- [`Example_KubernetesConfigMapExists_test.go`](Example_KubernetesConfigMapExists_test.go) - Kubernetes ConfigMap existence tests
- [`Example_KubernetesConfigMapYamlValueEqual_test.go`](Example_KubernetesConfigMapYamlValueEqual_test.go) - Kubernetes ConfigMap yaml value equality tests
- [`Example_KubernetesSecretExists_test.go`](Example_KubernetesSecretExists_test.go) - Kubernetes Secret existence tests
- [`Example_KubernetesDeploymentExists_test.go`](Example_KubernetesDeploymentExists_test.go) - Kubernetes Deployment existence tests
- [`Example_KubernetesCronJobExists_test.go`](Example_KubernetesCronJobExists_test.go) - Kubernetes CronJob existence tests
- [`Example_KubernetesValidateSshKeyInSecret_test.go`](Example_KubernetesValidateSshKeyInSecret_test.go) - Kubernetes SSH key validation in Secret tests
- [`Example_S3BucketExists_test.go`](Example_S3BucketExists_test.go) - S3 bucket existence tests (localhost only)
- [`Example_S3ObjectExists_test.go`](Example_S3ObjectExists_test.go) - S3 object existence tests (localhost only)
- [`Example_S3CreateMultipartUpload_test.go`](Example_S3CreateMultipartUpload_test.go) - S3 multipart upload creation tests (localhost only)

Each example test file contains both localhost and SSH jumphost test scenarios, except the S3 examples which only contain the localhost scenario (see [testsuite.spec.md](testsuite.spec.md)).

## Specifications

For specifications see [testsuite.spec.md](testsuite.spec.md)
