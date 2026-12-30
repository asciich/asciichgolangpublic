# hostreconciler specifications

These are the specifications for the [`hostreconciler` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The reconcile logic is implemented in `ReconcileOnce`.
- `ReconcileOnce` performs these steps in this order:
    - Reads and validates the whole desired state (`before_script`, hostname, network interfaces, `network.ipv6_enabled`, KVM, packages and docker compose projects) before anything is executed or changed. If the state is invalid, the host is left untouched.
    - Checks the root privileges needed by the configured actions (packages, KVM, `network.ipv6_enabled`). If they are missing, the host is left untouched.
    - Reconciles the system packages (`packages.system.install`):
        - Already installed packages are detected first. This check works offline.
        - The package index is refreshed only if at least one package is missing.
        - Only the missing packages are installed.
        - A run where every package is already installed changes nothing and does not touch the network.
    - Runs the `before_script` entries. The packages are already installed at this point. If one entry fails, the following steps are not applied.
    - Reads the desired hostname and applies it.
    - Enables or disables IPv6 if `network.ipv6_enabled` is set.
    - Reconciles the network interfaces (offloading first, then the layer 2 bridge).
    - Reconciles KVM (enable `libvirtd` before starting it).
    - Reconciles the docker compose projects, one after the other in lexical order.

## Packages

- The entries of `packages.system.install` are validated before anything is executed:
    - No empty entries.
    - No whitespace in a package name.
    - No leading `-`, so a name can't be read as a command-line option.
    - No duplicates.
- Packages are installed first: before the `before_script`, the hostname, the network, KVM and docker compose. So the `before_script` and all later steps can rely on them.
- Because of this order the `before_script` can't be used to prepare the package sources (e.g. to add an apt repository) for `packages.system.install`.
- The package manager is detected automatically (`apt-get`, `pacman` or `yay`). On Arch Linux `yay` is preferred if it is available, otherwise `pacman` is used.
- The installation is non-interactive (`apt-get install -y` with `DEBIAN_FRONTEND=noninteractive`, `pacman -S --noconfirm`, `yay -S --noconfirm`).
- On Arch Linux the index refresh runs `pacman -Sy` (or `yay -Sy` if `yay` is available). A partial upgrade is possible if the host isn't updated regularly.
- If the index refresh or the installation fails, the run stops with an error and the later steps (including the `before_script`) are not executed.

## IPv6

- `network.ipv6_enabled` is an optional boolean directly in the `network` section. It applies to the whole host, not to a single network interface.
    - `true`: IPv6 is enabled using `linuxutils.EnableIpV6` with `Persistent` set.
    - `false`: IPv6 is disabled using `linuxutils.DisableIpV6` with `Persistent` set.
    - Not set: IPv6 is left untouched.
- The change is **always permanent**: There is no option for a runtime-only change.
- It works on Debian derivates (e.g. raspbian) and on Arch Linux.
- Root privileges are checked before any change is applied, whenever the option is set (to `true` or to `false`).
- IPv6 is set **before** the network interfaces are reconciled, so bridges are created with the desired IPv6 state already in place.
- Unlike the other options `network.ipv6_enabled` is applied in both directions. Removing it from the config does not change the IPv6 state of the host.

## Additive reconciliation

- Removed packages, bridges, offloading settings, KVM settings and whole docker compose projects are never reverted.
- `network.ipv6_enabled` is the exception: it is applied in both directions as long as it is set. Removing the key leaves the IPv6 state untouched.
- Only services removed from an existing docker compose file are removed (orphans).

## Idempotency

- A repeated run only applies changes that differ from the desired state.
- Exception: the `before_script` entries run on every call and must be idempotent themselves.
