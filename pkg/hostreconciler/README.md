# hostreconciler

> Bring the GitOps approach to your hosts.

`hostreconciler` periodically reads a declarative configuration and
reconciles the current host to match it: **desired state in, converged host out.**

## Config structure

```text
<config-dir>/
├── host.yaml
└── docker_compose/              (optional)
    └── mydeployment/            ← docker compose project name
        ├── compose.yaml
        └── .env                 (optional)
```

### Minimal config

**`host.yaml`**

```yaml
---
hostname: host.example.com
```

### Full config

**`host.yaml`**

```yaml
---
before_script:
  - echo hello world
hostname: host.example.com
packages:
  system:
    install:
      - curl
      - htop
      - git
      - https://github.com/arduino/arduino-cli/releases/download/v1.6.0/arduino-cli_1.6.0-1_arm64.deb
kvm:
  start: true
  enable: true
network:
  ipv6_enabled: false
  interfaces:
    - name: enp0
      layer2_bridge: br0
      deactivate_offloading: true
```

**`docker_compose/mydeployment/compose.yaml`**

```yaml
services:
  hello:
    image: nginx:alpine
```

⚠️ All settings of a network interface must be in the **same** list item (only one `-` per interface).

### Reference: `host.yaml`

| Field                                         | Type       | Required | Default | Description                                                                                     |
|-----------------------------------------------|------------|:--------:|:-------:|-------------------------------------------------------------------------------------------------|
| `before_script`                               | `[]string` |    ❌    |         | Shell commands executed after the packages are installed and before the hostname, network, KVM and docker compose are applied. |
| `hostname`                                    | `string`   |    ✅    |         | Fully qualified hostname of the host.                                                           |
| `packages`                                    | `object`   |    ❌    |         | Package configuration of the host.                                                              |
| `packages.system`                             | `object`   |    ❌    |         | Packages managed by the system-wide package manager of the host (`apt-get`, `pacman` or `yay`). |
| `packages.system.install`                     | `[]string` |    ❌    |         | Packages that must be installed: package names or `https://` URLs of package files (`.deb`, `.pkg.tar.*`). Already installed packages are left untouched. |
| `kvm`                                         | `object`   |    ❌    |         | KVM configuration of the host.                                                                  |
| `kvm.start`                                   | `bool`     |    ❌    | `false` | Install the KVM packages and ensure `libvirtd` is running.                                      |
| `kvm.enable`                                  | `bool`     |    ❌    | `false` | Install the KVM packages and ensure `libvirtd` is started on boot.                              |
| `network`                                     | `object`   |    ❌    |         | Network configuration of the host.                                                              |
| `network.ipv6_enabled`                        | `bool`     |    ❌    | not set | `true` enables IPv6 on the whole host, `false` disables it. Always permanent: the change survives a reboot. If not set, IPv6 is left untouched. |
| `network.interfaces`                          | `list`     |    ❌    |         | Desired configuration of network interfaces (network cards).                                    |
| `network.interfaces[].name`                   | `string`   |    ✅    |         | Name of the network card, e.g. `enp0` (max. 15 characters).                                     |
| `network.interfaces[].layer2_bridge`          | `string`   |    ❌    |         | Layer 2 bridge to create with this network card attached, e.g. `br0`.                           |
| `network.interfaces[].deactivate_offloading`  | `bool`     |    ❌    | `false` | Deactivate TSO/GSO/GRO/LRO offloading for this network card.                                    |

## Order of a reconcile run

1. Read and validate the whole config (`host.yaml` and `docker_compose/`). If it's invalid, nothing is executed or changed.
2. Check root privileges if `packages.system.install` is not empty, or if `network.ipv6_enabled` is set (`true` or `false`), or if `kvm.start` or `kvm.enable` is set. If they are missing, nothing is executed or changed.
3. Reconcile `packages`. If a package can't be installed, the following steps are not executed.
4. Run `before_script`. If an entry fails, the following steps are not executed.
5. Apply `hostname`.
6. Apply `network.ipv6_enabled`.
7. Reconcile `network.interfaces`.
8. Reconcile `kvm`.
9. Reconcile the `docker_compose/` deployments (one after the other).

### `packages.system.install`

Installs packages using the system-wide package manager of the host. An entry is either a **package name** or an **`https://` URL of a package file**:

- Package names are used exactly as the package manager knows them, e.g. `curl` or `git`.
- The package manager is detected automatically:
    - `apt-get` (Debian/Ubuntu)
    - `pacman`/`yay` (Arch Linux). `yay` is preferred if it is available.
- First, every entry is checked against the packages that are already installed on the host. This check works offline.
- The package index is refreshed (`apt-get update`, `pacman -Sy` or `yay -Sy`) **only if at least one package is missing**. If all packages are already installed, the index is not refreshed and no network access is needed.
- ⚠️ On Arch Linux the index refresh runs `pacman -Sy` (or `yay -Sy`). If the host is not updated regularly, installing a package this way can leave the system partially upgraded.
- Only the missing packages are installed, non-interactively. Already installed packages are left untouched.
- Package names can differ between distributions. Use `before_script` or separate host configs if you manage mixed distributions.
- Packages are installed **first**: **before** `before_script`, `hostname`, `network`, `kvm` and `docker_compose/`. Therefore `before_script` can already use the installed packages (e.g. `curl`), and a package that a later step needs, such as `docker.io` for the compose deployments, can be installed here.
- ⚠️ Because the packages are installed before `before_script` runs, `before_script` can't be used to prepare the package sources (e.g. to add an apt repository or a keyring) for them.
- If a package is also installed by `kvm`, nothing happens twice (idempotent).
- If the index refresh or the installation fails, for example because a package does not exist, the run stops with an error. The steps after it (`before_script`, `hostname`, `network`, `kvm`, `docker_compose/`) are not executed.
- Idempotent: A run where every package is already installed changes nothing and does not touch the network.

#### Install from a URL

An entry starting with `https://` is a package file which is downloaded and installed. This is implemented in the [packagemanager](../packagemanager/packagemanager.spec.md) package:

- Supported are `.deb` files (`apt-get`) and `.pkg.tar.*` files (`pacman`/`yay`, installed with `pacman -U`). The file type must match the package manager of the host.
- The package name and version are read from the file name:
    - `.deb`: `<name>_<version>_<architecture>.deb`, e.g. `arduino-cli_1.6.0-1_arm64.deb`.
    - Arch Linux: `<name>-<pkgver>-<pkgrel>-<architecture>.pkg.tar.zst`.
- If the package is already installed in exactly this version, **nothing is downloaded** and nothing is changed.
- If the package is not installed or installed in another version, the file is downloaded and installed. Dependencies are resolved using the repositories of the package manager. A different installed version is replaced, also by an older version: **the version of the URL is the desired one**.
- If the file name does not follow the naming convention above, the file is downloaded on **every** run to read the package name and version. Prefer URLs with a conventional file name.
- The download uses `curl` or, if it is not installed, `wget`.
- Only `https` is supported, without credentials in the URL.
- Package names are installed first, then the URLs in the given order.
- ⚠️ The package file is installed with root privileges and its integrity is not verified. Use trusted sources and pin the version in the URL (e.g. `.../v1.6.0/...` instead of `.../latest/...`).
- ⚠️ The architecture in the file name must match the host, otherwise the installation fails.

Example:

```yaml
packages:
  system:
    install:
      - curl
      - htop
      - https://github.com/arduino/arduino-cli/releases/download/v1.6.0/arduino-cli_1.6.0-1_arm64.deb
```

### `before_script`

- The entries are executed in the given order on the host, after the packages of `packages.system.install` are installed.
- Every entry runs in its own `bash -e -o pipefail -c <entry>`:
    - Multi-line entries (YAML block scalar `|`) stop at the first failing command.
    - Shell state (e.g. `cd`, exported variables) is **not** shared between entries.
- Execution stops at the first failing entry. The following steps (`hostname`, `network`, `kvm`, `docker_compose/`) are not applied. The packages are already installed at this point.
- The entries run with the privileges of the hostreconciler process.

⚠️ `before_script` is executed on **every** reconcile run. Write the commands in an idempotent way (e.g. `mkdir -p` instead of `mkdir`).

Multi-line example:

```yaml
before_script:
  - echo hello world
  - |
    mkdir -p /opt/example
    touch /opt/example/marker
```

### `network.ipv6_enabled`

Reconciled using `EnableIpV6` and `DisableIpV6` of [linuxutils](../osutils/linuxutils/README.md), both with `Persistent` set:

- `ipv6_enabled: false` disables IPv6, `ipv6_enabled: true` enables it. If the option is not set, IPv6 is left untouched.
- Applies to the **whole host** (all existing and all future network interfaces). It is therefore set directly in `network` and not per entry of `network.interfaces`.
- **Always permanent:** The change is applied instantly and survives a reboot. There is no runtime-only mode.
    - Disabling writes `/etc/sysctl.d/99-disable-ipv6.conf`.
    - Enabling removes this file again.
- Works on Debian derivates (e.g. raspbian) and on Arch Linux.
- Applied **before** `network.interfaces`, so bridges like `br0` are created with the desired IPv6 state already in place.
- Requires root privileges, both for `true` and for `false`. They are checked before anything is executed or changed.
- Idempotent: If IPv6 is already in the desired state and the sysctl file is up to date (or absent), nothing is changed.
- ⚠️ Enabling only removes the file written by the hostreconciler. If IPv6 is disabled by another sysctl file (e.g. written by hand), it is enabled now, but may be disabled again after a reboot.
- ⚠️ Enabling fails if the running kernel has no IPv6 support (e.g. `ipv6.disable=1` on the kernel command line).

Examples:

```yaml
network:
  ipv6_enabled: false   # Disable IPv6 permanently
```

```yaml
network:
  ipv6_enabled: true    # Enable IPv6 permanently
```

### `network.interfaces[].deactivate_offloading`

Reconciled using `DeactivateOffloading` of [networkcardutils](../netutils/networkcardutils/README.md):

- Deactivates TCP segmentation offload (TSO/TSO6), generic segmentation offload (GSO), generic receive offload (GRO) and large receive offload (LRO).
- Applied instantly (ethtool ioctl) and persistent across reboots (systemd link file `/etc/systemd/network/10-<name>-no-offload.link`).
- Known workaround for network card hangs like the e1000e "Detected Hardware Unit Hang".
- Idempotent: Already deactivated features and an up to date link file are left untouched.

### `network.interfaces[].layer2_bridge`

Reconciled using `CreateLayer2Bridge` of [networkcardutils](../netutils/networkcardutils/README.md):

- The bridge takes over the MAC address of the network card and gets its IP configuration using DHCP.
- Applied instantly and persistent across reboots (systemd-networkd files in `/etc/systemd/network/`).
- Idempotent: An already existing and up to date bridge is left untouched.

If both are set, offloading is deactivated before the bridge is created.

### `kvm`

Reconciled using [installkvm](../vmutils/kvmutils/installkvm/README.md):

- `kvm.enable`: Uses `Enable` to install missing KVM packages and enable the `libvirtd` systemd service (started on boot). `libvirtd` is **not** started by this option alone.
- `kvm.start`: Uses `Start` to install missing KVM packages and start the `libvirtd` systemd service. `libvirtd` is **not** enabled by this option alone.
- Set both options so `libvirtd` is running now **and** after a reboot.
- If both are set, `libvirtd` is enabled before it is started.
- The installed packages depend on the package manager of the host:
    - `apt-get` (Debian/Ubuntu): `qemu-system-x86`, `qemu-utils`, `libvirt-daemon-system`, `libvirt-clients`, `virtinst`, `ovmf`.
    - `pacman`/`yay` (Arch Linux): `qemu-system-x86`, `qemu-img`, `libvirt`, `virt-install`, `dnsmasq`, `edk2-ovmf`.
- KVM is reconciled **after** `network.interfaces`, so bridges like `br0` used by the virtual machines already exist when `libvirtd` starts.
- Idempotent: Already installed packages and an already running/enabled `libvirtd` are left untouched.

### `docker_compose/<deployment>/`

Every deployment is reconciled using `UpByComposeYamlPath` of [commandexecutordockercomposeutils](../containerutils/dockerutils/dockercomposeutils/commandexecutordockercomposeutils/README.md)
(equivalent to `cd docker_compose/<deployment> && docker compose up --detach --remove-orphans`):

- Every subdirectory of `docker_compose/` is one deployment. The **directory name is the docker compose project name**:
    - Only lowercase letters, digits, `-` and `_`, starting with a lowercase letter or digit.
    - Unique by design, so deployments never treat each other's services as orphans.
- Every deployment directory contains **exactly one** of `compose.yaml`, `compose.yml`, `docker-compose.yaml` or `docker-compose.yml`.
- A top level `name` in the compose file is optional. If set, it must equal the deployment directory name.
- `.env`, bind mounts, `env_file` and `build` contexts are resolved relative to the deployment directory.
- The deployments are applied one after the other in **lexical order** of their directory names. Use prefixes like `10-`, `20-` to control the order.
- `*.yaml` / `*.yml` files directly inside `docker_compose/` are rejected. Hidden entries and other files (e.g. `README.md`) are skipped.
- Services removed from a compose file are removed from the host (`--remove-orphans`).
- Idempotent: Already running services are left untouched.

## Requirements

- Linux.
- `bash` (only if `before_script` is configured).
- Root privileges (only if `packages.system.install` is not empty, or `network.ipv6_enabled` is set, or at least one network interface has `layer2_bridge` or `deactivate_offloading: true`, or `kvm.start` or `kvm.enable` is `true`).
- `packages.system.install`:
    - A supported package manager (`apt-get`, `pacman` or `yay`).
    - Access to the package servers, but only if at least one package is missing.
    - For URLs: `curl` or `wget`, `dpkg-query` (`.deb`) or `pacman` (`.pkg.tar.*`), and `https` access to the host of the URL, but only if the package is not installed in the requested version.
- `ipv6_enabled`: A Debian derivate (e.g. raspbian) or Arch Linux, which read `/etc/sysctl.d/*.conf` at boot. A kernel with IPv6 support if IPv6 has to be enabled.
- `layer2_bridge`: An active and enabled `systemd-networkd`.
- `deactivate_offloading`: systemd/udev (existing `/etc/systemd/network/` directory).
- `kvm`:
    - systemd (to manage the `libvirtd` service).
    - A supported package manager (`apt-get`, `pacman` or `yay`) with access to the package servers.
    - A CPU with hardware virtualization support (Intel VT-x/AMD-V) enabled in the BIOS/UEFI to run virtual machines.
- `docker_compose/`: Docker Compose v2 plugin (`docker compose`) and access to the docker daemon.

## Validation

Performed for the whole config before anything is executed or changed:

- `before_script` contains no empty entries.
- `packages.system.install` contains no empty entries.
- `packages.system.install` contains no duplicates.
- Every entry in `packages.system.install` contains no whitespace and does not start with `-`, so it can't be read as a command-line option.
- Every URL in `packages.system.install` uses `https`, has a host, contains no credentials, points to a file with a supported name (`.deb` or `.pkg.tar[.<compression>]`) and contains only supported characters in the file name.
- `name` is set and is a valid interface name.
- A network interface is defined only once.
- `layer2_bridge` (if set) is a valid interface name and differs from `name`.
- A layer 2 bridge is used by only one network interface.
- Nested bridges (a configured `layer2_bridge` also listed as `name`) are not supported.
- `network.ipv6_enabled` (if set) is a boolean.
- `kvm.start` and `kvm.enable` (if set) are booleans.
- Root privileges are available if `packages.system.install` is not empty, or if `network.ipv6_enabled` is set, or if `kvm.start` or `kvm.enable` is `true`.
- Every deployment directory name is a valid docker compose project name.
- Every deployment directory contains exactly one compose file which is valid YAML.
- A top level `name` in a compose file (if set) equals its deployment directory name.
- No compose files are placed directly inside `docker_compose/`.

ℹ️ Reconciliation is **additive**, with one exception:

- Removing a package or URL from `packages.system.install` (or the whole `packages` section) does **not** uninstall it.
- `network.ipv6_enabled` is the exception: it is applied in **both** directions. Change it from `false` to `true` to enable IPv6 again. Removing the key (or the whole `network` section) leaves IPv6 in its current state: it neither enables nor disables it.
- Removing `layer2_bridge` (or the whole entry) does **not** remove the bridge from the host.
- Removing `deactivate_offloading` or setting it to `false` does **not** reactivate offloading.
- Removing `kvm.start` or setting it to `false` does **not** stop `libvirtd`.
- Removing `kvm.enable` or setting it to `false` does **not** disable `libvirtd`.
- Removing the `kvm` section does **not** uninstall the KVM packages.
- Removing a whole deployment directory does **not** stop its project. Run `docker compose -p <deployment> down` manually.

## Specifications

For specifications see [hostreconciler.spec.md](hostreconciler.spec.md)
