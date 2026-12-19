# AGENTS.md for asciichgolangpublic

This file contains the rules ("constitution") which apply to the whole repository and its codebase, followed by the workflow instructions for agents.

## Imports

### Go source code

- The module path of this repository is `gitlab.asciich.ch/tools/asciichgolangpublic.git`. All packages of this repository must be imported using this module path **in Go source files (`*.go`)**:
    - Use:
        ```golang
        import (
            "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/logging"
            "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/tracederrors"
        )
        ```
    - Instead of:
        ```golang
        import (
            "github.com/asciich/asciichgolangpublic/pkg/logging"
            "github.com/asciich/asciichgolangpublic/pkg/tracederrors"
        )
        ```

### Public vs. private documentation

This repository is also published to `github.com`. Which module path to reference therefore depends on whether the Markdown file is published:

- **`README.md` (root and all sub directories) is public.** It is published to `github.com`:
    - References to this repository (imports, `go install`, `go get`, links, ...) **must** use `github.com/asciich/asciichgolangpublic`.
    - References to `gitlab.asciich.ch` **must not** appear in any `README.md`.
- **`README_PRIVATE.md` is not part of the published repository.**
    - References to `gitlab.asciich.ch` are allowed and expected here.
    - Use it for information which only applies to the internal GitLab setup.
- Do **not** "fix" or "unify" the module path in a `README.md` to match the Go source code. The different paths are intentional.
    - Avoid changes like this in any `README.md`:
        ````diff
         Currently only `go install` is supported:
         ```bash
        -go install github.com/asciich/asciichgolangpublic/cmd/asciichgolangpublic@latest
        +go install gitlab.asciich.ch/tools/asciichgolangpublic.git/cmd/asciichgolangpublic@latest
         ```
        ````
    - This also applies to bulk operations such as search-and-replace, module path renames, refactorings, and automatic code or documentation generation. Review every changed `README.md` before committing.
- When a Go code snippet is copied from a `.go` file into a `README.md`, replace the `gitlab.asciich.ch/tools/asciichgolangpublic.git` imports with `github.com/asciich/asciichgolangpublic`.
- Before committing, verify that no public README references the private host. This command must return no matches:
    ```bash
    grep -rn "gitlab.asciich.ch" --include=README.md .
    ```

## Function Naming

### `List...` vs. `List...Names`

- Functions returning **objects** and functions returning **names** must be clearly distinguishable by their name:
    - `List<Resource>s` returns objects representing the resources (e.g. `ListVolumes` returns objects representing the volumes).
    - `List<Resource>Names` returns a `[]string` containing the names of the resources (e.g. `ListVolumeNames` returns a list of volume names).
- Whenever a slice of strings (`[]string`) containing names is returned, the `Names` suffix **must** be used.
- The resource noun stays **singular** in front of the `Names` suffix:
    - Use: `ListVolumeNames`, `ListContainerNames`, `ListObjectNames`
    - Instead of: `ListVolumesNames`, `ListContainersNames`, `ListObjectsNames`
- A function without the `Names` suffix must **not** return a `[]string` of names:
    - Instead of:
        ```golang
        func ListVolumes(ctx context.Context) ([]string, error) // Misleading: returns names, not volume objects
        ```
    - Use:
        ```golang
        func ListVolumes(ctx context.Context) ([]Volume, error)  // Returns objects representing the volumes
        func ListVolumeNames(ctx context.Context) ([]string, error) // Returns the names of the volumes
        ```
- If both variants exist, the `List...Names` function should reuse the `List...` function (where reasonable) to avoid duplicated code (see [Implementation](#implementation)).

### Sorting of `List...Names` results

- `List...Names` functions **must always** return the names **sorted alphabetically**.
    - This keeps results the same every time, regardless of the order in which the underlying system (API, shell command, file system, ...) returns them.
    - It makes output stable for CLI usage, logs, and comparisons in tests.
- Sort with the standard library right before returning (byte-wise lexicographic order, e.g. uppercase before lowercase):
    ```golang
    sort.Strings(ret)
    ```
- Callers must be able to rely on the sorting. Do **not** sort the result again after calling a `List...Names` function.
- The sorting rule applies to **all** implementations (`native...`, `commandexecutor...`, and the convenience functions in the parent package). This way the [Cross-Implementation Testing](#cross-implementation-testing) returns the exact same result for every implementation.
- Every `List...Names` function needs a test validating that the returned names are sorted:
    ```golang
    require.True(t, sort.StringsAreSorted(volumeNames))
    ```

### Implementation example

```golang
func ListVolumeNames(ctx context.Context) ([]string, error) {
    logging.LogInfoByCtxf(ctx, "List volume names started.")

    volumes, err := ListVolumes(ctx)
    if err != nil {
        return nil, err
    }

    ret := []string{}
    for _, volume := range volumes {
        name, err := volume.GetName()
        if err != nil {
            return nil, err
        }

        ret = append(ret, name)
    }

    sort.Strings(ret)

    logging.LogInfoByCtxf(ctx, "List volume names finished. Found '%d' volumes.", len(ret))

    return ret, nil
}
```

## Implementation

- For execution on localhost the `native...` are used. Native in this case means natively implemented in golang without external `exec`
- For working with jumphosts the CommandExecutor approach is used. Instead of using go native libraries shell commands are used.
    - Do not rely on the exit code 1 to check if a resource exists:
        - Instead of `ls abc.txt` where return code 0 means `abc.txt` exists and all others mean either it does not exist or there was an error...
        - Use a `sh` like `sh -c 'ls abc.txt &>/dev/null && echo yes || echo no'` and check for `yes`, `no` or other values (which indicate an error). This way we are sure the execution itself was performed.
- The default variable name in small functions is `ret`:
    - Use:
        ```golang
        return ret, nil
        ```
    - Instead of:
        ```golang
        return toReturn, nil
        ```
- For loops with a fixed number of iterations use the integer range form (requires Go 1.22 or newer).
  This rule also applies to test cases:
    - Use:
        ```golang
        for i := range 2 {
            // ...
        }
        ```
    - Instead of:
        ```golang
        for i := 0; i < 2; i++ {
            // ...
        }
        ```
    - If the loop variable is not needed omit it, since an unused loop variable does not compile:
        ```golang
        for range 2 {
            // ...
        }
        ```
- Public/exported functions must be written in an idempotent way.
    - Use `logging.LogChanged...` to log which change was performed.
    - Use `logging.LogInfo...` if desired state is already in place.
- Use `defer` instead of cleanup calls at the end of a function.
  This rule also applies to test cases.
  Since all functions are implemented in an idempotent way it is safe to use `defer`:
    - Use:
        ```golang
        defer kubernetes.DeleteClusterRoleByName(ctx, roleName)
        ```
    - Instead of:
        ```golang
        func doWork(ctx context.Context, roleName string) {
            // ... do the work

            // Cleanup at the end of the function
            mustutils.Must0(kubernetes.DeleteClusterRoleByName(ctx, roleName))
        }
        ```
- Avoid creating `tracederrors` without assigning them to a variable or return them.
    - Example:
        - This is highly likely a mistake:
            ```golang
            tracederrors.TracedErrorf("ReadCloser process for command '%s' finished with error: %w", fullCommandJoined, err) // missing return statement in front of the line
            ```
        - And must be returned:
            ```golang
            return tracederrors.TracedErrorf("ReadCloser process for command '%s' finished with error: %w", fullCommandJoined, err) // correct
            ```
- Instead of `tracederrors.TracedError(err.Error())` use `tracederrors.TracedError(err)`. This function has built-in `error` handling.
- Avoid silent `nil` error returns:
    - Instead of
        ```golang
        func doSomething(ctx context.Context) error {
            err := stepA()
            if err != nil {
                return nil // Usually this indicates a programming mistake. Correct to return err if it makes sense.
            }

            err = stepB()
            if err != nil {
                return err
            }

            return nil
        }
        ```
    - Use:
        ```golang
        func doSomething(ctx context.Context) error {
            err := stepA()
            if err != nil {
                logging.LogInfoByCtxf(ctx, "Reason why its ok to ignore this: %s", err) // If there is really a reason to return nil here add a log message explaining why.
                return nil
            }

            err = stepB()
            if err != nil {
                return err
            }

            return nil
        }
        ```
    - This rule applies to **library/reusable functions**, which must always return the `error`. CLI commands follow a different, fail-fast convention (see [CLI Commands](#cli-commands)).
- For filenames:
    - Do not use `_methods<.extension>` suffix. Instead of `add_methods.go` use `add.go`.
- This repository is organized in many sub packages which must be used to reduce duplicated code.
    - Only explicitly listed packages can import `os/exec` directly. All other must reuse the functions provided by the `commandexecutor` package:
        - The `commandexecutor` package must use the `os/exec` directly.
        - The `osutils` package must use `os/exec` in the `func Which(command string) (string, error)` implementation.
        - The `nativefiles` or `nativefilesoo` package must be used instead of `os.MkdirAll` or `os.Create`.
- Use the `gopdf` library to manipulate PDF files using golang.

## Root Privileges

- Functions which require root privileges (e.g. changing network card settings, writing to `/etc`, managing system services) **must** check if they are running as root **before** starting any work.
    - Use `userutils.IsRunningAsRoot(ctx)` from `gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/userutils` for this check on localhost.
    - Use `commandexecutoruserutils.IsRunningAsRoot(ctx, commandExecutor)` for command executors like containers and remote hosts.
    - The check is done **after** the validation of the input parameters but **before** the "started" log message and before any IO or change is performed. This way a function never leaves a half applied state behind because of missing privileges.
    - If not running as root, return a `tracederrors` error which names the function/operation and explains that root privileges are required.
    - Example:
        ```golang
        func DeactivateOffloading(ctx context.Context, networkCardName string) error {
            if networkCardName == "" {
                return tracederrors.TracedErrorEmptyString("networkCardName")
            }

            isRoot, err := userutils.IsRunningAsRoot(ctx)
            if err != nil {
                return err
            }

            if !isRoot {
                return tracederrors.TracedErrorf("Deactivate offloading for network card '%s' requires root privileges.", networkCardName)
            }

            logging.LogInfoByCtxf(ctx, "Deactivate offloading for network card '%s' started.", networkCardName)

            // ... perform the work
        }
        ```
- Only require root where it is really needed:
    - Read-only functions (e.g. `Is...`, `Get...`, `List...`) which work as a normal user **must not** require root. This keeps them usable for monitoring and checks.
- Document in the doc comment of the function if root privileges are required.
- In `commandexecutor...` implementations the root check must be performed on the **target machine** using the `commandexecutor` (e.g. evaluating `id -u`), since the privileges of the local user are irrelevant for remote execution.

## CLI Commands

- The distinction between **CLI commands** and **library/reusable functions** determines how errors are handled:
    - In **CLI commands** (e.g. `cobra` command implementations) it mostly makes no sense to handle errors gracefully. Failing fast is the desired behavior. Use the `mustutils` package to fail on error.
    - In **library/reusable functions** it is important to **always return the `error`** instead of using `panic` or `LogFatal` (see also [Avoid silent `nil` error returns](#implementation)). This keeps the functions reusable and lets the caller decide how to handle failures.
- Do **not** introduce `...OrLogFatal` convenience functions. Instead reuse the already existing functions that return an `error` and wrap the call with `mustutils.Must...` inside the CLI command.
    - Use:
        ```golang
        func NewMkdirCmd() *cobra.Command {
            const short = "Ensure a directory exists"

            cmd := &cobra.Command{
                Use:   "mkdir",
                Short: short,
                Long: short + `

Usage:
    ` + os.Args[0] + ` files mkdir <path>`,

                Run: func(cmd *cobra.Command, args []string) {
                    ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

                    if len(args) != 1 {
                        logging.LogFatal("Please specify exactly one path for the directory to create.")
                    }

                    path := args[0]

                    mustutils.Must0( // Use the mustutils to fail on error ...
                        nativefiles.CreateDirectory(ctx, path, &filesoptions.CreateOptions{}), // ... and reuse already existing functions.
                    )

                    logging.LogGoodByCtxf(ctx, "Directory '%s' ensured to exist.", path)
                },
            }

            return cmd
        }
        ```
    - Instead of:
        ```golang
        func NewMkdirCmd() *cobra.Command {
            const short = "Ensure a directory exists"

            cmd := &cobra.Command{
                Use:   "mkdir",
                Short: short,
                Long: short + `

Usage:
    ` + os.Args[0] + ` files mkdir <path>`,

                Run: func(cmd *cobra.Command, args []string) {
                    ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

                    if len(args) != 1 {
                        logging.LogFatal("Please specify exactly one path for the directory to create.")
                    }

                    path := args[0]

                    nativefiles.MkdirAllOrLogFatal(ctx, path) // Do NOT introduce OrLogFatal functions

                    logging.LogGoodByCtxf(ctx, "Directory '%s' ensured to exist.", path)
                },
            }

            return cmd
        }
        ```
- Summary of the two flavors:
    - **CLI command** → fail fast via `mustutils.Must...` on top of an existing error-returning function.
    - **Library/reusable function** → return the `error`, never `panic`/`LogFatal` and never provide an `...OrLogFatal` variant.
- CLI flags:
    - Instead of:
        ```golang
        cmd.Flags().BoolVar(&useSudo, "sudo", false, "Use sudo for the hostnamectl set-hostname command")
        ```
    - Use:
        ```golang
        cmd.Flags().Bool("sudo", false, "Use sudo for the hostnamectl set-hostname command")

        // and in the Run function:
        sudo := mustutils.Must(cmd.Flags().GetBool("sudo"))
        ```

### One file per command

- Every cobra command is implemented in its **own file**. Do **not** define multiple `New...Cmd` functions in the same file.
- Command packages are named `<name>cmd` (e.g. `backupcmd`) and follow this layout:
    - `root.go` defines the command the package is named after and registers all subcommands with `AddCommand`. **Every `<name>cmd` package contains at least a `root.go`**, even if it has no subcommands.
    - Every subcommand lives in its own file named after the subcommand (e.g. `create.go` for `create`, `restore.go` for `restore`).
    - Do not use suffixes like `_cmd` or `_command` for the filenames. Use `restore.go` instead of `restore_cmd.go`.
- Function naming:
    - `root.go` provides `New<Name>Cmd` (e.g. `NewBackupCmd`).
    - Every subcommand file provides `New<Subcommand>Cmd` (e.g. `NewCreateCmd`, `NewRestoreCmd`).
    - Only the `New...Cmd` functions are exported. Helpers used by a single command stay private and live in the same file as the command.
- If a subcommand has subcommands on its own, it gets its own `<subname>cmd` sub package (with its own `root.go`) instead of growing the parent package.
- The `root.go` only wires the commands together. The actual work is done by reusing library functions (see above), not by implementing logic in the command files.

Use:

```
backupcmd/
backupcmd/root.go     // Defines the 'backup' command and includes the subcommands.
backupcmd/create.go   // Defines the 'backup create' command.
backupcmd/restore.go  // Defines the 'backup restore' command.
```

`backupcmd/root.go`:

```golang
package backupcmd

import (
    "os"

    "github.com/spf13/cobra"
)

func NewBackupCmd() *cobra.Command {
    const short = "Backup and restore docker volumes."

    cmd := &cobra.Command{
        Use:   "backup",
        Short: short,
        Long: short + `

Usage:
    ` + os.Args[0] + ` container docker volumes backup <create|restore> [flags]
`,
    }

    cmd.AddCommand(
        NewCreateCmd(),
        NewRestoreCmd(),
    )

    return cmd
}
```

`backupcmd/create.go`:

```golang
package backupcmd

import (
    "os"

    "github.com/spf13/cobra"
    "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/containerutils/dockerutils"
    "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/contextutils"
    "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/mustutils"
)

func NewCreateCmd() *cobra.Command {
    const short = "Backup a docker volume to a tar archive."

    cmd := &cobra.Command{
        Use:   "create",
        Short: short,
        Long: short + `

Usage:
    ` + os.Args[0] + ` container docker volumes backup create --volume <volume-name> --archive <archive-path>

Usage example:
    ` + os.Args[0] + ` container docker volumes backup create --volume my-volume --archive /backups/my-volume.tar.gz
`,
        Run: func(cmd *cobra.Command, args []string) {
            ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

            volumeName := mustutils.Must(cmd.Flags().GetString("volume"))
            archivePath := mustutils.Must(cmd.Flags().GetString("archive"))

            mustutils.Must0(dockerutils.BackupVolume(ctx, volumeName, archivePath))
        },
    }

    cmd.Flags().String("volume", "", "Name of the docker volume to backup")
    cmd.Flags().String("archive", "", "Path to the tar archive file to create")

    mustutils.Must0(cmd.MarkFlagRequired("volume"))
    mustutils.Must0(cmd.MarkFlagRequired("archive"))

    return cmd
}
```

`backupcmd/restore.go`:

```golang
package backupcmd

import (
    "os"

    "github.com/spf13/cobra"
    "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/containerutils/dockerutils"
    "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/contextutils"
    "gitlab.asciich.ch/tools/asciichgolangpublic.git/pkg/mustutils"
)

func NewRestoreCmd() *cobra.Command {
    const short = "Restore a docker volume from a tar archive."

    cmd := &cobra.Command{
        Use:   "restore",
        Short: short,
        Long: short + `

Usage:
    ` + os.Args[0] + ` container docker volumes backup restore --volume <volume-name> --archive <archive-path>

Usage example:
    ` + os.Args[0] + ` container docker volumes backup restore --volume my-volume --archive /backups/my-volume.tar.gz
`,
        Run: func(cmd *cobra.Command, args []string) {
            ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

            volumeName := mustutils.Must(cmd.Flags().GetString("volume"))
            archivePath := mustutils.Must(cmd.Flags().GetString("archive"))

            mustutils.Must0(dockerutils.RestoreVolume(ctx, volumeName, archivePath))
        },
    }

    cmd.Flags().String("volume", "", "Name of the docker volume to restore")
    cmd.Flags().String("archive", "", "Path to the tar archive file to restore from")

    mustutils.Must0(cmd.MarkFlagRequired("volume"))
    mustutils.Must0(cmd.MarkFlagRequired("archive"))

    return cmd
}
```

Instead of:

- Defining `NewCreateCmd` and `NewRestoreCmd` together in one file (e.g. `backupcmd/backup.go`).

## IP Address Handling

- Whenever an IP address has to be **validated** or is taken as an **input parameter**, the functions provided by the [iputils](./pkg/netutils/iputils/README.md) package **must** be used. Do **not** reimplement IP validation logic (e.g. calling `net.ParseIP` directly) anywhere else in the repository.
- Whenever an IP address is returned by a function, the functions provided by the [iputils](./pkg/netutils/iputils/README.md) package **must** be used to validate them before they are returned.

### Available functions

The `iputils` package provides two flavors of validation for each IP variant:

- **Boolean check** (`Is...`): returns `(bool, error)`. The `error` is only non-nil for invalid input such as an empty string. The `bool` reports whether the address is valid.
    - `IsValidIP(ctx, ip)` – valid IPv4 **or** IPv6.
    - `IsValidIPv4(ctx, ip)` – valid IPv4 only.
    - `IsValidIPv6(ctx, ip)` – valid IPv6 only.
- **Assertion check** (`Check...`): returns `error`. Returns `nil` if valid, an empty-string error for empty input, or the matching sentinel error otherwise.
    - `CheckValidIP(ctx, ip)` – returns `ErrInvalidIP` if invalid.
    - `CheckValidIPv4(ctx, ip)` – returns `ErrInvalidIPv4` if invalid.
    - `CheckValidIPv6(ctx, ip)` – returns `ErrInvalidIPv6` if invalid.

### Choosing between `Is...` and `Check...`

- Use the **`Check...`** functions when an invalid IP is an error condition (e.g. validating an input parameter at the start of a function). They integrate directly with the standard early-return error handling:
    ```golang
    func ConnectToHost(ctx context.Context, ip string) error {
        err := iputils.CheckValidIP(ctx, ip)
        if err != nil {
            return err
        }

        // ... continue with a guaranteed valid IP
    }
    ```
- Use the **`Is...`** functions when validity is a normal branching decision rather than an error (e.g. deciding between an IPv4 and IPv6 code path):
    ```golang
    isV4, err := iputils.IsValidIPv4(ctx, ip)
    if err != nil {
        return err
    }

    if isV4 {
        // handle IPv4
    } else {
        // handle IPv6
    }
    ```

### Sentinel errors and their helpers

- The package exposes the sentinel errors `ErrInvalidIP`, `ErrInvalidIPv4`, and `ErrInvalidIPv6`.
- To inspect an error returned by the `Check...` functions, use the provided predicates instead of comparing errors directly. They correctly handle wrapped errors via `errors.Is`:
    - `IsInvalidIPError(err)` – true for any invalid-IP sentinel (`ErrInvalidIP`, `ErrInvalidIPv4`, or `ErrInvalidIPv6`).
    - `IsInvalidIPv4Error(err)` – true only for `ErrInvalidIPv4`.
    - `IsInvalidIPv6Error(err)` – true only for `ErrInvalidIPv6`.

### Conventions

- All `iputils` functions take a `context.Context` as their first parameter and log a validation result via `logging.LogInfoByCtxf`. Always pass a proper context through.
- Empty input strings must be treated as an error (`tracederrors.TracedErrorEmptyString("ip")`), never silently as "invalid". This distinguishes a programming/usage error (missing value) from a genuinely invalid IP.
- Because `iputils` operates purely on in-memory data (no file/network I/O), it does **not** require `native...` / `commandexecutor...` dual implementations (see [Generic Functions](#generic-functions)).

## URL Handling

- Whenever a URL has to be **parsed**, **validated** or is taken as an **input parameter**, the functions provided by the [urlsutils](./pkg/urlsutils/README.md) package **must** be used. Do **not** reimplement URL parsing logic (e.g. calling `url.Parse` or `url.ParseRequestURI` from `net/url` directly, checking for `://` manually or concatenating `scheme + "://" + host`) anywhere else in the repository.
- This applies to URLs from **every source**, including:
    - Function parameters of library/reusable functions.
    - **CLI input** such as arguments and flags (e.g. `--url`, `--endpoint`, `--registry`).
    - Configuration files, environment variables and other external data.
- Defaults for scheme, hostname and port are **not** added by hand. They are provided via `urlsoptions.ParseOptions`, so every caller gets the same behavior.
- Exceptions: the `urlsutils` package itself (it is the only place which wraps `net/url` parsing) and URLs which are already parsed by a library (e.g. `http.Request.URL`).
- Calling `urlsutils.Parse...` and reading env vars inside `Run` counts as wiring, not as "additional logic" in the sense of `defaultclicommands.spec.md`. Defaults for the `ParseOptions` are defined in the corresponding library package (e.g. `ollamautils.GetUrlParseOptions()`), not in the CLI command.

### Available functions

- `ParseUrl(ctx, toParse, options)` returns a `*url.URL`.
    - Use it if the individual parts of the URL are needed (e.g. `Hostname()`, `Port()`, `Path`, `Query()`).
- `ParseUrlAsString(ctx, toParse, options)` performs `ParseUrl` and additionally returns the URL directly as `string`.
    - Use it if the URL is only passed on (e.g. to an HTTP client, a configuration file or another command).
- Both functions follow exactly the same rules and return the same errors. For the complete rules and examples see [urlsutils.spec.md](./pkg/urlsutils/urlsutils.spec.md).

### Options

- `urlsoptions.ParseOptions` provides the defaults `DefaultScheme`, `DefaultHost` and `DefaultPort`.
    - A default is only used if the input does not provide the corresponding part. Explicit values in the input are never overridden.
    - A zero value (`""` or `0`) means "not set" and is never added.
    - `nil` options behave like empty options: no defaults are applied.
- Always set the defaults in the `ParseOptions` instead of adding them with string operations before or after parsing:
    - Use:
        ```golang
        parsedUrl, err := urlsutils.ParseUrl(ctx, rawUrl, &urlsoptions.ParseOptions{
            DefaultScheme: "https",
            DefaultPort:   8443,
        })
        if err != nil {
            return err
        }
        ```
    - Instead of:
        ```golang
        if !strings.Contains(rawUrl, "://") {
            rawUrl = "https://" + rawUrl // Do NOT add defaults by hand
        }

        parsedUrl, err := url.Parse(rawUrl) // Do NOT call net/url directly
        if err != nil {
            return err
        }
        ```

### Sentinel errors

- The package exposes the sentinel errors `ErrEmptyURL`, `ErrMissingScheme`, `ErrMissingHost` and `ErrInvalidPort`.
- To inspect an error returned by the parse functions, use `errors.Is` (in tests `require.ErrorIs`). Do not compare error strings.
- An empty input is only accepted if the options provide a `DefaultHost`. Otherwise `ErrEmptyURL` is returned. It is never silently treated as "no URL".

### CLI input

- URLs given on the command line are parsed in the `Run` function of the command with `mustutils.Must...` on top of the parse functions (fail fast, see [CLI Commands](#cli-commands)). Do **not** introduce `...OrLogFatal` variants.
- Pass the raw string of the flag or argument to the parse function. Do not trim, prefix or split it beforehand.
- Pass the URL on as parsed `*url.URL` or as the string returned by `ParseUrlAsString`. Do not hand the raw CLI string on to other functions.
- Use:
    ```golang
    Run: func(cmd *cobra.Command, args []string) {
        ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

        rawUrl := mustutils.Must(cmd.Flags().GetString("url"))

        endpoint := mustutils.Must(urlsutils.ParseUrlAsString(ctx, rawUrl, &urlsoptions.ParseOptions{
            DefaultScheme: "https",
            DefaultPort:   8443,
        }))

        mustutils.Must0(registry.Login(ctx, endpoint))
    },
    ```
- Instead of:
    ```golang
    Run: func(cmd *cobra.Command, args []string) {
        ctx := contextutils.GetVerbosityContextByCobraCmd(cmd)

        rawUrl := mustutils.Must(cmd.Flags().GetString("url"))

        mustutils.Must0(registry.Login(ctx, rawUrl)) // The raw CLI input is handed on without parsing and defaults.
    },
    ```
- Document the defaults in the flag description so users know what is filled in:
    ```golang
    cmd.Flags().String("url", "", "URL of the registry. Missing scheme defaults to 'https', missing port to '8443'.")
    ```

### Logging and credentials

- A URL may contain userinfo with a password (`https://user:password@example.com`).
    - `ParseUrlAsString` and `url.URL.String()` include the password.
    - Never log such a URL with `String()`. Use `url.URL.Redacted()` for log messages instead.
    - Use:
        ```golang
        logging.LogInfoByCtxf(ctx, "Connecting to '%s'.", parsedUrl.Redacted())
        ```
    - Instead of:
        ```golang
        logging.LogInfoByCtxf(ctx, "Connecting to '%s'.", parsedUrl.String()) // May leak the password into logs.
        ```

### Conventions

- All `urlsutils` functions take a `context.Context` as their first parameter. Always pass a proper context through.
- IPv6 addresses must be written in brackets (`[::1]`). They are validated with the [iputils](./pkg/netutils/iputils/README.md) package, see [IP Address Handling](#ip-address-handling).
- Because `urlsutils` operates purely on in-memory data (no file/network I/O), it does **not** require `native...` / `commandexecutor...` dual implementations (see [Generic Functions](#generic-functions)).
- Tests which need a URL as input or expected value use the parse functions as well, instead of building the URL with string concatenation.

### Checking for violations

- When asking for checking the repo consistency (see [Consistency check](#consistency-check)), direct `net/url` parsing outside of `urlsutils` must be found and replaced. This command must return no matches besides the `urlsutils` package itself:
    ```bash
    grep -rnE "url\.Parse(RequestURI)?\(" --include=*.go . | grep -v "pkg/urlsutils/"
    ```

## Package Organization: Native and CommandExecutor Implementations

- For packages where functions interact with files, network, or external systems, provide **two implementation subpackages**:
    1. **`native<packagename>`**: Implements the logic using native Go libraries. Works only on the local machine.
    2. **`commandexecutor<packagename>`**: Implements the logic using the `commandexecutor` in combination with shell commands. This allows execution on remote machines (e.g. over SSH).
- **Both subpackages must implement the same set of functions** so the functionality stays the same regardless of whether it is executed locally or on a remote machine.
- The `commandexecutor...` functions take an additional `commandexecutor` parameter compared to their `native...` counterparts.

### Naming Conventions

- The native subpackage is named `native<packagename>` (e.g. `nativex509utils`, `nativetruststoreutils`).
- The commandexecutor subpackage is named `commandexecutor<packagename>` (e.g. `commandexecutorx509utils`, `commandexecutortruststoreutils`).
- The parent package (e.g. `x509utils`) provides **convenience functions** that delegate to the `native...` implementation. This allows callers who only need local execution to use the simpler API without explicitly choosing an implementation.

### Adding a New Function

1. Implement the function in **both** `native<packagename>` and `commandexecutor<packagename>`.
2. Add a convenience wrapper in the parent package that calls the `native...` implementation.
3. Add an `Example_<FunctionName>_test.go` in the parent package containing a well-commented example test for documentation purposes.
    - The **file name** uses the underscore: `Example_<FunctionName>_test.go`.
    - The **function name** inside the file does **not** use the underscore: `Example<FunctionName>()`.
    - See [Example function naming](#example-function-naming).

### Generic Functions

- Functions that operate purely on in-memory data (e.g. `GetCommonName(cert *x509.Certificate) (string, error)`) and do **not** require file or network access are placed in a dedicated `generic<packagename>` subpackage (e.g. `genericx509utils`).
- These functions do not need dual implementations since they have no I/O dependencies.

### Object-Oriented Packages (`oo` suffix)

- For packages that provide procedural/functional APIs (functions taking explicit parameters), an **object-oriented wrapper package** can be provided with the suffix `oo`.
- Naming: `<packagename>oo` (e.g. `nativefilesoo`, `commandexecutorexecoo`, `commandexecutorbashoo`).
- The `oo` package defines **structs** that hold state (e.g. a file path, a connection) and provides **methods** on those structs that delegate to the underlying procedural package.
- The methods retrieve the necessary parameters from the struct's fields instead of requiring them as explicit function arguments.
- Example:
    - Procedural style in `nativefiles`:
        ```golang
        func Delete(ctx context.Context, pathToDelete string, options *filesoptions.DeleteOptions) error {
            // implementation
        }
        ```
    - Object-oriented style in `nativefilesoo`:
        ```golang
        func (f *File) Delete(ctx context.Context, options *filesoptions.DeleteOptions) error {
            path, err := f.GetPath()
            if err != nil {
                return err
            }
            return nativefiles.Delete(ctx, path, options)
        }
        ```
- The `oo` package **must not** reimplement logic. It only wraps calls to the underlying procedural package.
- This pattern applies to both `native...oo` and `commandexecutor...oo` packages.

### Package Structure Example

```
pkg/<domain>/<packagename>/
├── commandexecutor<packagename>/   # Shell-based implementation (works remotely)
├── native<packagename>/            # Native Go implementation (local only)
├── generic<packagename>/           # Pure in-memory helpers (no I/O)
├── <packagename>options/           # Options structs used by the functions
├── Example_<Function>_test.go      # Documentation examples (one per convenience function). Contains the function Example<Function>() (no underscore!)
├── <packagename>_test.go           # Cross-implementation tests (loop over all impls)
├── <packagename>.go                # Convenience functions delegating to native impl
├── README.md
└── <packagename>.spec.md
```

### Cross-Implementation Testing

- Tests in the parent package directory validate that **all implementations behave identically**.
- This is achieved by defining an implementation struct (e.g. `x509Implementation`) that holds function references for each implementation variant.
- A `getX509Implementations()` function returns a slice of all implementations to test, including:
    - The convenience functions from the parent package itself.
    - The `native...` implementation.
    - The `commandexecutor...` implementations (one per supported executor, e.g. `exec` and `bash`).
- Every test iterates over all implementations and runs the same assertions for each:
    ```golang
    func Test_SomeFunction(t *testing.T) {
        implementations := getX509Implementations()

        for _, impl := range implementations {
            t.Run(impl.Name+"_description of test case", func(t *testing.T) {
                // test logic using impl.SomeFunction(...)
            })
        }
    }
    ```
- Additionally, dedicated tests validate that all implementations return the **exact same result** for identical inputs.

## Logging

- Functions which perform IO or otherwise take longer **must** log a "started" and a "finished" message.
- Use `logging.LogInfoByCtxf` with a context parameter for both messages.
- The "started" message is logged **before** the main work begins.
- The "finished" message is logged **after** the work completes successfully, ideally including a summary (e.g. count of results).
- Example:
    ```golang
    func ListObjectNames(ctx context.Context, client *minio.Client, bucketName string) ([]string, error) {
        if client == nil {
            return nil, tracederrors.TracedErrorNil("client")
        }

        if bucketName == "" {
            return nil, tracederrors.TracedErrorEmptyString("bucketName")
        }

        logging.LogInfoByCtxf(ctx, "List objects in bucket '%s' started.", bucketName)

        objectChannel := client.ListObjects(ctx, bucketName, minio.ListObjectsOptions{
            Recursive: true,
        })

        objectNames := []string{}
        for object := range objectChannel {
            if object.Err != nil {
                return nil, tracederrors.TracedErrorf("There is an object.Err while listing the object in the bucket '%s': %w", bucketName, object.Err)
            }
            objectNames = append(objectNames, object.Key)
        }

        sort.Strings(objectNames)

        logging.LogInfoByCtxf(ctx, "List objects in bucket '%s' finished. There are '%d' objects in the bucket.", bucketName, len(objectNames))

        return objectNames, nil
    }
    ```

## Waiting and Periodic Execution

- Do **not** use `time.Sleep` in non-test code to wait or to repeat work. A sleep can't be interrupted. A cancelled context (Ctrl+C, `SIGTERM`, timeout) is only noticed after the sleep ends.
- Use a timer or ticker in a `select` together with `ctx.Done()`:
    - `time.NewTicker` for work which is repeated at a fixed interval.
    - `time.NewTimer` for a single wait (e.g. a retry backoff).
- Always stop them with `defer ticker.Stop()` / `defer timer.Stop()`.
    - A `defer` inside a loop only runs when the function returns. Put a single wait into a small helper function, see the example below.
- Do not use `time.After` inside loops. It allocates a new timer in every iteration.
- `time.NewTicker` panics if the interval is `<= 0`. Validate the interval first and return a `tracederrors` error.
- A function which runs until the context is cancelled returns `nil` when the cancellation is the reason it stopped. Log this, as required by [Avoid silent `nil` error returns](#implementation).
- The loop belongs in the library function, not in the CLI command. The CLI command creates a context which is cancelled on `SIGINT`/`SIGTERM` with `signal.NotifyContext` and passes it on (see [CLI Commands](#cli-commands)).
- In tests do not use `time.Sleep` to wait for a condition. Use `require.Eventually`.
- Use:
    ```golang
    // Repeats work every interval until the context is cancelled.
    func RunPeriodically(ctx context.Context, interval time.Duration, work func(ctx context.Context) error) error {
        if work == nil {
            return tracederrors.TracedErrorNil("work")
        }

        if interval <= 0 {
            return tracederrors.TracedErrorf("interval must be greater than 0 but is '%s'", interval)
        }

        logging.LogInfoByCtxf(ctx, "Run periodically every '%s' started.", interval)

        ticker := time.NewTicker(interval)
        defer ticker.Stop()

        for {
            err := work(ctx)
            if err != nil {
                return err
            }

            select {
            case <-ctx.Done():
                logging.LogInfoByCtxf(ctx, "Run periodically stopped because the context is done: %s", ctx.Err())
                return nil
            case <-ticker.C:
            }
        }
    }

    // Waits for the given duration or until the context is cancelled.
    func wait(ctx context.Context, duration time.Duration) error {
        timer := time.NewTimer(duration)
        defer timer.Stop()

        select {
        case <-ctx.Done():
            return tracederrors.TracedErrorf("Wait of '%s' interrupted: %w", duration, ctx.Err())
        case <-timer.C:
            return nil
        }
    }
    ```
- Instead of:
    ```golang
    for {
        mustutils.Must0(doWork(ctx))
        time.Sleep(interval) // Not interruptible: ignores a cancelled context and the code after the loop is unreachable.
    }
    ```

## Documentation

- All `Example_*_test.go` files are meant for documentation. They must all be listed and linked in the corresponding `README.md`. This is done as a bullet point list.
- All package names mentioned in a markdown file must be a link to the README.md of the mentioned package.
- Every `README.md` is public (see [Public vs. private documentation](#public-vs-private-documentation)). It must reference this repository using `github.com/asciich/asciichgolangpublic` and never `gitlab.asciich.ch`.
- Content which is only relevant for the internal GitLab setup (e.g. internal URLs, GitLab CI details, `gitlab.asciich.ch` import paths) belongs in `README_PRIVATE.md`.

## Testing

- In tests use the `require` package for condition checks.
- Use `require` to check for no error:
    - Use:
        ```golang
        require.NoError(t, err)
        ```
    - Instead of:
        ```golang
        if err != nil {
            panic(err)
        }
        ```
- Use `require.NoError(t, err)` to check for no error and `require.Error(t, err)` to check for an error. Do not use the less specific `require.Nil(t, err)` or `require.NotNil(t, err)` for errors.
- Test files must use the external test package (e.g. `package nativegit_test` instead of `package nativegit`) to ensure only exported API is tested.
- Reuse existing functions to set up test preconditions:
    - Do **not** reimplement logic in tests (e.g. using raw shell commands via `RunCommand...`) if the repository already provides a function for it. The rule to reuse sub packages and avoid duplicated code (see [Implementation](#implementation)) applies to tests as well.
    - Since all exported functions are idempotent, they can be used to directly **ensure** the desired precondition (e.g. a file is absent) instead of only **checking** it. This makes tests independent of leftovers from previous runs and of the initial state of the test environment.
    - Use:
        ```golang
        t.Run("creates initiator name file when it does not exist", func(t *testing.T) {
            err := commandexecutorfile.Delete(ctx, container, "/etc/iscsi/initiatorname.iscsi", &filesoptions.DeleteOptions{})
            require.NoError(t, err)

            // ... continue with the test logic
        })
        ```
    - Instead of:
        ```golang
        t.Run("creates initiator name file when it does not exist", func(t *testing.T) {
            // First ensure the file does not exist in the container
            stdout, err := container.RunCommandAndGetStdoutAsString(
                ctx,
                &parameteroptions.RunCommandOptions{
                    Command: []string{"sh", "-c", "test -f /etc/iscsi/initiatorname.iscsi && echo 'exists' || echo 'not exists'"},
                },
            )
            require.NoError(t, err)
            require.Contains(t, stdout, "not exists")

            // ... continue with the test logic
        })
        ```
- Unit Test Structure:
    - Use t.Run subtests for distinct assertions
        - When a single test function validates multiple distinct behaviors or cases, each case must be wrapped in its own t.Run subtest. This provides clearer test output, allows individual subtests to be run in isolation, and makes failures easier to identify.
        - Instead of:
            ```golang
            func TestHost_GetHostByHostnameReturnsCorrectType(t *testing.T) {
                host, err := hostsutils.GetHostByHostname("localhost")
                require.NoError(t, err)
                _, ok := host.(*nativehost.NativeHost)
                require.True(t, ok, "GetHostByHostname('localhost') must return a NativeHost")

                host, err = hostsutils.GetHostByHostname("example.com")
                require.NoError(t, err)
                _, ok = host.(*commandexecutorhost.CommandExecutorHost)
                require.True(t, ok, "GetHostByHostname('example.com') must return a CommandExecutorHost")
            }
            ```
        - Use:
            ```golang
            func TestHost_GetHostByHostnameReturnsCorrectType(t *testing.T) {
                t.Run("localhost must return NativeHost", func(t *testing.T) {
                    host, err := hostsutils.GetHostByHostname("localhost")
                    require.NoError(t, err)
                    _, ok := host.(*nativehost.NativeHost)
                    require.True(t, ok, "GetHostByHostname('localhost') must return a NativeHost")
                })

                t.Run("any other hostname must return a CommandExecutorHost", func(t *testing.T) {
                    host, err := hostsutils.GetHostByHostname("example.com")
                    require.NoError(t, err)
                    _, ok := host.(*commandexecutorhost.CommandExecutorHost)
                    require.True(t, ok, "GetHostByHostname('example.com') must return a CommandExecutorHost")
                })
            }
            ```
- Testing internal/private functions:
    - By default, private functions are **not** tested directly. They are tested indirectly through the exported API that calls them (see the external test package rule above).
    - Only if direct testing of a private function is truly required, place these tests in a dedicated file named `<package_name>_internals_test.go`.
        - This file **must** use the internal test package, i.e. `package <package_name>` **without** the `_test` suffix.
            - Use:
                ```golang
                package nativegit
                ```
            - Instead of:
                ```golang
                package nativegit_test
                ```
        - This is the **only** exception to the external test package rule. All tests of exported API must still reside in external test packages (`package <package_name>_test`).
        - Keep tests of private functions isolated in the `<package_name>_internals_test.go` file so that the separation between public API tests and internal tests stays explicit and easy to find.
- All deep copy related functions need unittest (e.g. `GetDeepCopy()`).
    - It's important to validate maps and slices are handled correctly by the deep copy functions.

### Example function naming

- Example functions are checked by `go vet` (analyzer `tests`) and must follow the Go naming rules. A malformed name is reported as `has malformed example suffix`.
- **File name** and **function name** follow different rules. Do not mix them up:
    - File name: `Example_<FunctionName>_test.go` (with underscore, see [Adding a New Function](#adding-a-new-function)).
    - Function name: `Example<FunctionName>` (**no** underscore between `Example` and the identifier).
- Naming table:

    | Function name | Documents |
    |---|---|
    | `Example()` | the package |
    | `ExampleIsInteractive()` | the function `IsInteractive` |
    | `ExampleFile_Delete()` | the method `Delete` of the type `File` |
    | `ExampleIsInteractive_stdin()` | a second example for `IsInteractive` with the suffix `stdin` |

- An underscore is only allowed in front of a **suffix** (variant of an example) or to separate a type from its method. A suffix must start with a **lowercase** letter.
- Use:
    ```golang
    // File: Example_IsInteractive_test.go
    func ExampleIsInteractive() {
        // ...
    }
    ```
- Instead of:
    ```golang
    // File: Example_IsInteractive_test.go
    func Example_IsInteractive() { // Malformed: the suffix 'IsInteractive' starts with an uppercase letter.
        // ...
    }
    ```
- The referenced function, type or method must exist in the package. Otherwise `go vet` reports an unknown identifier.
- Examples without an `// Output:` comment are only compiled and not executed. This is expected for examples whose result depends on the environment (e.g. terminal, network).

## Container handling

- Avoid installing things in containers. Use container images which already include what is needed. Relying on the package servers is not a good practice.

## Editing files

- Always use `sudo` to make yourself the owner of the files or directories to adjust.
- Use the `file_editor` to modify files. There is no need to use shell commands for this. Make only small changes at a time to ensure the generated JSON is valid and parseable. More but small changes are preferred.
- After file edit is done check all `README.md` besides the files modified. Keep all of them up to date.

## Specifications

- Specifications are directly written into the package directories. They are always named `<packagename>.spec.md`.
- All specifications have to be linked in the `README.md` of the same package as:
    ```markdown
    ## Specifications

    For specifications see [<packagename>.spec.md](<packagename>.spec.md)
    ```
- Specifications are hierarchically organized. Every `<packagename>.spec.md` counts for the subdirectories/subpackages as well.
    - Ensure every `<packagename>.spec.md` has this header:
        ```markdown
        # <packagename> specifications

        These are the specifications for the [`<packagename>` package](README.md).

        <extends line>
        ```
    - Replace `<extends line>` depending on whether a parent specification is available:
        - Parent specification available:
            ```markdown
            This document extends the parent specifications [parent.spec.md](../parent.spec.md).
            ```
        - No parent specification available:
            ```markdown
            This document extends the [AGENTS.md](/AGENTS.md).
            ```
- Whenever a `<packagename>.spec.md` exists the corresponding `README.md` in the same directory must exist as well.
- A `README.md` without `<packagename>.spec.md` is totally fine.
- Packages without `<packagename>.spec.md` and without `README.md` are allowed. They only need to be added if their content adds value.

## Consistency check

When asking for checking the repo consistency:
- Correct spelling errors in comments and all MarkDown files.
- Validate all specifications are met.
- Validate the spec headers use the correct wording. This command must return no matches:
    ```bash
    grep -rn "This are the specifications" --include=*.spec.md .
    ```
- Validate the example function names (see [Example function naming](#example-function-naming)):
    - `go vet ./...` must not report any `malformed example suffix`.
    - This command must return no matches (an underscore followed by an uppercase letter directly after `Example`):
        ```bash
        grep -rnE "func Example_[A-Z]" --include=*_test.go .
        ```
- Validate that no `time.Sleep` is used in non-test code (see [Waiting and Periodic Execution](#waiting-and-periodic-execution)). Every match must be replaced by a timer or ticker. This command must return no matches:
    ```bash
    grep -rn "time\.Sleep(" --include=*.go . | grep -v "_test.go"
    ```

## Interactive chat: multi-file output

This section applies when an agent runs in an **interactive chat without direct file access** (e.g. a web chat, where the user copies the answer into the local file system). If the agent can edit files itself (e.g. with the `file_editor`), edit the files directly, see [Editing files](#editing-files).

- If a request creates or changes **two or more files**, return **all of them in one single knowledge file**. The user restores them with one copy and paste and one command, instead of copying every file by hand.
- The knowledge file uses the format of [`ConcatFilesToKnowledgeFile`](./pkg/aiutils/README.md). It is read by [`ExtractKnowledgeFileToFiles`](./pkg/aiutils/README.md), which is also available as the CLI command `ai extract-knowledge-file-to-files`. For the complete format see [aiutils.spec.md](./pkg/aiutils/aiutils.spec.md).
- A request for a single file is answered with a normal code block. A knowledge file is not needed there.

### Rules for the knowledge file

- Put the knowledge file into **one** code block, so the copy button of the chat copies exactly the knowledge file.
    - The code block contains **only** blocks. No explanations, headings or comments between or around the blocks. Text outside of a block makes the extraction fail.
    - Use a code fence which is longer than every fence inside the files (e.g. four backticks if a file contains triple backticks), so Markdown files do not break the code block.
- Every file is one block:
    ```
    ----------
    path: <path>
    date: <current date and time as RFC 3339>
    ----- <path> start -----
    <content>
    ----- <path> end -----
    ```
- `<path>`:
    - Relative to the repository root. The command is always run from the repository root.
    - No absolute paths and no `..`. The extraction uses the path exactly as written and overwrites existing files.
    - The same path in the `path:`, `start` and `end` line.
    - Every path appears only once.
- `<content>`:
    - Always the **complete** new content of the file. Never a diff, a snippet or placeholders like `// ... rest unchanged`.
    - Unchanged files are not included.
    - Keep the indentation (tabs in Go files) and the line endings (`\n`) exactly.
    - Every file ends with a newline. Files without a trailing newline can not be represented.
    - Do not write a line which is exactly the `end` line of its own block (`----- <path> end -----`) into the content.
- Files can **not** be deleted, renamed, or have their permissions set with a knowledge file. List such operations as shell commands after the code block (e.g. `git rm old.go`, `git mv a.go b.go`, `chmod +x script.sh`).

### Structure of the answer

1. One short sentence of what is done, and a list of the files with one line per file (created or changed).
2. The knowledge file as one code block.
3. The command to restore the files, in a separate code block. Use the clipboard variant of your system, or a file:
    ```bash
    wl-paste | asciichgolangpublic ai extract-knowledge-file-to-files
    ```
    ```bash
    asciichgolangpublic ai extract-knowledge-file-to-files knowledge.txt
    ```
4. Shell commands for deletions, renames and permissions, if needed.
5. The checks to run afterwards (e.g. `git diff`, `go build ./...`, `go vet ./...`).

### Checking the answer before sending

- Every path appears once, in all three lines of the block.
- No file is shortened or replaced by a placeholder.
- The code block contains no text outside of blocks.
- No file contains its own `end` line.


## Working method for agents

- If a spec leaves a design choice open, **decide, write the decision in one sentence in the final summary, and continue**. Do not re-evaluate options you have already decided.
- Limit planning: after reading the spec, the AGENTS.md and the affected package, write a task list and **start editing**. Do not deliberate for more than a few paragraphs without a tool call.
- Work in this order, one file per step: library code, library tests, CLI command, README, then build and test.
- Stop and ask only if the spec contradicts the AGENTS.md or a requirement cannot be met. Name the exact conflict.
- After writing or changing a test or example, run `go vet` on the affected package before finishing. Fix every reported problem.

## Environment notes

- Test suites for `kindutils` / `kubernetesutils` / `filesutils/commandexecutorfile` (container-based) require a running Docker daemon and a kind cluster. This sandbox cannot provide that: it is an unprivileged container (`CapEff: 0`, seccomp blocks `unshare` even for root), so `dockerd` cannot extract image layers (`unshare: operation not permitted`). In such environments, verify with `go build ./...`, `go vet ./...`, `gofmt -l` and compile-only test runs (`go test -run "TestNoSuchTest" ./pkg/...`) instead of full test execution.
- Files in this repository may be owned by uid 1001; before editing with `file_editor`, take ownership with `sudo chown -R openhands:openhands <dir>` (AGENTS.md "Editing files" rule).
