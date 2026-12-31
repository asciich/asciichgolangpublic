# asciichgolangpublic

**Disclaimer: This is a single person project often adjusting to new findings and introducing new ideas fast without keeping backward compatibility.**

This module helps to write infrastructure and/or automation related microservices and CLIs easier and faster.
By providing a lot of convenience functions, sanity checks during runtime and detailed error messages it can be used to write easy to understand software to automate repeatable work.
The focus is on ease of use and developer speed instead of algorithm speed and computer resource efficiency.

## Provided functionality

* [ansibleutils](pkg/ansibleutils/): Work with Ansible.
* [commandexecutor](pkg/commandexecutor/): Run arbitrary shell commands ([exec](pkg/commandexecutor/commandexecutorexecoo/), [bash](pkg/commandexecutor/commandexecutorbashoo/), [powershell](pkg/commandexecutor/commandexecutorpowershelloo/)).
* [containerutils](pkg/containerutils/): Work with containers.
	* [containerimagehandler](pkg/containerutils/containerimagehandler/): Handle container images without the need of a container runtime (e.g. no Docker required.)
	* [dockerutils](pkg/containerutils/dockerutils/) Work with Docker.
* [datatypes](pkg/datatypes/):
	* [pointerutils](pkg/datatypes/pointerutils/): Helper functions to handle pointer or get pointers from datatypes, useful to initialize structs directly with pointer values.
* [fluxutils](pkg/fluxutils/): Work with FluxCD.
* [fileformats](pkg/fileformats/): Work with different file formats:
	* [jsonutils](pkg/fileformats/jsonutils/): Work with JSON
	* [yamlutils](pkg/fileformats/yamlutils/): Work with YAML
* [filesutils](pkg/filesutils/): Work with files.
* [helmutils](pkg/helmutils/): Work with helm and helmcharts.
* [hostreconciler](pkg/hostreconciler/): Reconcile a host (VM or physical host).
* [hostsutils](pkg/hostsutils/): Handle hosts like physical machines and VMs.
* [httputils](pkg/httputils/): High level easy to use HTTP client and testserver.
* [gitutils](pkg/gitutils/): Work with GIT version control system.
	* [gitlabutils](pkg/gitutils/gitlabutils/): Work with Gitlab.
* [installutils](pkg/installutils/): Install binaries from various sources (URL, archive or local file).
* [kindutils](pkg/kubernetesutils/kindutils/): Handle KinD/ Kubernetes in Docker.
* [netutils](pkg/netutils/): Network utilities for various network-related tasks.
    * [dnsutils](pkg/netutils/dnsutils/): Work with DNS.
    * [macaddresses](pkg/netutils/macaddresses/): Handle MAC addresses.
    * [publicips](pkg/netutils/publicips/): Get public IP addresses.
    * [vpnutils](pkg/netutils/vpnutils/): Work with VPN solutions.
        * [headscaleutils](pkg/netutils/vpnutils/headscaleutils/): Work with Headscale.
        * [tailscaleutils](pkg/netutils/vpnutils/tailscaleutils/): Work with Tailscale.
* [kubernetesutils](pkg/kubernetesutils/): Work with K8s/ Kubernetes.
* [osutils](pkg/osutils/):
	* [unixfilepermissionsutils](pkg/osutils/unixfilepermissionsutils/): Convert human readable file permissions (also known as mode) into values and back.
* [pgp](pkg/pgp/):
	* [gnupgutils](pkg/pgp/gnupgutils/): Handle GnuPG.
* [pythonutils](pkg/pythonutils/): Work with Python programming language.
	* [virtualenvutils](pkg/pythonutils/virtualenvutils/): Work with Python's `virtualenv`.
* [runbook](pkg/runbook/): An easy way to define runbooks (also called workflows in other tools) to automatize tasks step by step.
* [sshutils](pkg/sshutils/): SSH utilities for key generation, management, and client operations.
    * Test SSH server implementations for testing SSH-related functionality:
        * [testsshserver](pkg/sshutils/testsshserver/): Test SSH server running on the local machine.
        * [kubernetestestsshserver](pkg/kubernetesutils/kubernetestestsshserver/): Test SSH server running as pod inside a Kubernetes cluster.
* [storage](pkg/storage/):
	* [S3 storage](pkg/storage/s3/)
* [testutils](pkg/testutils/README.md):
	* [testsuite](pkg/testutils/testsuite/README.md): An easy way to create and run test suites.
* [uuidutils](pkg/uuidutils/): Work with UUIDs.
* [versionutils](pkg/versionutils/): Handle versions.
* [vmutils](pkg/vmutils/): Utils for VirtualMachine handling.
	* [kvmutils](pkg/vmutils/kvmutils/): KVM/QEMU virtual machine utilities using libvirt.
* [x509utils](pkg/tlsutils/x509utils/): Handle X509 certificates used for TLS/SSL.

## Design choices, principles and background information

* Design choices:
	* Function which return an error must not panic.
	* Use `Set` and `Get` functions which allows to validate input and output on every access:
		* Especially when using the provided functions to quickly automatize some stuff validating all inputs as a first step in every function helps to avoid unwanted side effects.
	* While there were a lot of `MustABC` functions introduced this project moves towards removing them except in favor of using `mustutils.Must`
	* `CheckAbc` functions evaluate if `Abc` is given. If given `nil`, otherwise an error is returned.
	* As default there is no log output as silent CLI's are easier to handle if glued together e.g. in Bash scripts. While verbosity was initially set by `verbose` bool this is projects moves towards replacing it in favor of using `context.Context`. See [`contextutils`](pkg/contextutils)
	* Short cuts and code hacks are not nice but still better than doing things by hand. They are at least a good starting point of what functionality is needed and can be improved over time.
* Releasing:
	* Release often: Every (small) improvement is an improvement and will be released as soon as possible.
	* This repository will never reach v1: There will be always be breaking changes if needed to improve the code.
	* Everytime the code base is touched it should look better than before.
* Readability:
	* An end user of this repository should be able to write readable code.
* Background information:
	* Currently this is a one man show.
	* It bases purely on some code I wrote at home in my free time used for automating my personal homelab.


## Logging

To provide easy readable CLI output its recommended to use the provided logging functions:

```golang
package main

import "github.com/asciich/asciichgolangpublic/logging"

func main() {
	logging.LogInfo("Shown without additional color.")
	logging.LogInfof("Shown without additional color. %s", "Also available with formatting.")

	logging.LogGood("Good messages are green.")
	logging.LogGoodf("Good messages are green. %s", "Also available with formatting.")

	logging.LogChanged("Changes are purple.")
	logging.LogChangedf("Changes are purple. %s", "Also available with formatting.")

	logging.LogWarn("Warnings are yellow.")
	logging.LogWarnf("Warnings are yellow. %s", "Also available with formatting.")

	logging.LogError("Errors are red.")
	logging.LogErrorf("Errors are red. %s", "Also available with formatting.")

	logging.LogFatalf("Fatal will exit with a red error message and exit code %d", 1)
}
```

Output produced by this example code:

![](docs/log_example.png)

For JSON logging add set the env var `LOG_FORMAT=json`.

## Software name and version

Use the [`binaryinfo` package](/pkg/binaryinfo/) to define the name and the version of your binary.
This info will also be printed as part of [`TracedError`](/pkg/tracederrors/).

## Errors

It's recommended to use [`TracedError`](/pkg/tracederrors/) whenever an error occurs with a custom error message to provide additional debug information.

See the [tracederrors package](/pkg/tracederrors/) for details.
