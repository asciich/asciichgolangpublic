package packageurl

import (
	"context"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// downloadTimeoutSeconds is the maximum duration of a single download.
const downloadTimeoutSeconds = "900"

// Package is a package which is installed from the package file behind a URL.
type Package struct {
	// The URL the package file is downloaded from.
	URL string

	// The file name of the package file, taken from the URL.
	FileName string

	// Package name and version of the package inside the file.
	Name    string
	Version string

	// Path of the downloaded file. Empty as long as the file is not downloaded yet.
	LocalPath string
}

// InstallOptions are the options for Install.
type InstallOptions struct {
	// Allow overwriting files owned by other packages and changing held packages.
	Force bool

	// Run the install command using sudo.
	UseSudo bool
}

func run(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, command ...string) (string, error) {
	return commandExecutor.RunCommandAndGetStdoutAsString(
		contextutils.WithSilent(ctx),
		&parameteroptions.RunCommandOptions{
			Command: command,
		},
	)
}

func isCommandAvailable(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, command string) bool {
	_, err := run(ctx, commandExecutor, "which", command)
	return err == nil
}

// NewWorkDir creates a temporary directory on the system behind the command executor.
// The directory is readable by everyone so the unprivileged user apt uses can read the package files.
// Remove it using RemoveWorkDir.
func NewWorkDir(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor) (string, error) {
	if commandExecutor == nil {
		return "", tracederrors.TracedErrorNil("commandExecutor")
	}

	out, err := run(ctx, commandExecutor, "mktemp", "-d", "-t", "packagemanager-XXXXXX")
	if err != nil {
		return "", err
	}

	workDir := strings.TrimSpace(out)
	if workDir == "" || !strings.HasPrefix(workDir, "/") {
		return "", tracederrors.TracedErrorf("Unexpected output of mktemp: '%s'.", out)
	}

	_, err = run(ctx, commandExecutor, "chmod", "0755", workDir)
	if err != nil {
		return "", err
	}

	return workDir, nil
}

// RemoveWorkDir removes a directory created by NewWorkDir. Errors are only logged.
func RemoveWorkDir(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, workDir string) {
	if commandExecutor == nil || workDir == "" || !strings.Contains(workDir, "packagemanager-") {
		return
	}

	_, err := run(ctx, commandExecutor, "rm", "-rf", workDir)
	if err != nil {
		logging.LogWarnByCtxf(ctx, "Failed to remove temporary directory '%s': %v", workDir, err)
	}
}

// Download downloads the package file into 'workDir' and returns the path of the file.
//
// 'curl' is used if available, otherwise 'wget'.
// curl refuses redirects to other schemes than https. The wget fallback only uses https URLs
// but can't strictly refuse a redirect to http.
func Download(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, rawURL string, fileName string, workDir string) (string, error) {
	if commandExecutor == nil {
		return "", tracederrors.TracedErrorNil("commandExecutor")
	}

	err := Validate(ctx, rawURL)
	if err != nil {
		return "", err
	}

	if workDir == "" {
		return "", tracederrors.TracedErrorEmptyString("workDir")
	}

	destPath := workDir + "/" + fileName

	logging.LogInfoByCtxf(ctx, "Download package file from '%s' to '%s' started.", rawURL, destPath)

	switch {
	case isCommandAvailable(ctx, commandExecutor, "curl"):
		_, err = run(ctx, commandExecutor,
			"curl", "-fsSL",
			"--proto", "=https", "--proto-redir", "=https",
			"--max-time", downloadTimeoutSeconds,
			"-o", destPath,
			rawURL,
		)
	case isCommandAvailable(ctx, commandExecutor, "wget"):
		_, err = run(ctx, commandExecutor,
			"wget", "-q", "--https-only",
			"--timeout="+downloadTimeoutSeconds,
			"-O", destPath,
			rawURL,
		)
	default:
		return "", tracederrors.TracedError("Installing a package from a URL requires 'curl' or 'wget' but none of them is installed.")
	}

	if err != nil {
		return "", tracederrors.TracedErrorf("Failed to download '%s': %w", rawURL, err)
	}

	_, err = run(ctx, commandExecutor, "chmod", "0644", destPath)
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Download package file from '%s' to '%s' finished.", rawURL, destPath)

	return destPath, nil
}

// installedVersions returns the installed versions of the package. Empty if the package is not installed.
//
// A failing query command means "not installed" (same behavior as the IsPackageInstalled of the backends).
func installedVersions(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, format Format, name string) ([]string, error) {
	ret := []string{}

	switch format {
	case FormatDeb:
		out, err := run(ctx, commandExecutor, "dpkg-query", "-W", "-f=${Status}|${Version}\n", "--", name)
		if err != nil {
			return ret, nil
		}

		for _, line := range strings.Split(out, "\n") {
			status, version, ok := strings.Cut(strings.TrimSpace(line), "|")
			if ok && strings.HasPrefix(status, "install ok installed") && version != "" {
				ret = append(ret, strings.TrimSpace(version))
			}
		}

		return ret, nil
	case FormatPacman:
		out, err := run(ctx, commandExecutor, "pacman", "-Q", "--", name)
		if err != nil {
			return ret, nil
		}

		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) == 2 && fields[0] == name {
				ret = append(ret, fields[1])
			}
		}

		return ret, nil
	}

	return nil, tracederrors.TracedErrorf("Unknown package file format '%s'.", format)
}

// inspectPackageFile reads package name and version from a downloaded package file.
func inspectPackageFile(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, format Format, filePath string) (string, string, error) {
	var out string
	var err error
	var nameKey, versionKey string

	switch format {
	case FormatDeb:
		out, err = run(ctx, commandExecutor, "dpkg-deb", "-f", filePath, "Package", "Version")
		nameKey, versionKey = "Package", "Version"
	case FormatPacman:
		out, err = run(ctx, commandExecutor, "env", "LC_ALL=C", "pacman", "-Qip", filePath)
		nameKey, versionKey = "Name", "Version"
	default:
		return "", "", tracederrors.TracedErrorf("Unknown package file format '%s'.", format)
	}

	if err != nil {
		return "", "", err
	}

	values := parseKeyValueLines(out)
	name := values[nameKey]
	version := values[versionKey]

	if name == "" || version == "" {
		return "", "", tracederrors.TracedErrorf("Unable to read package name and version of the package file '%s'.", filePath)
	}

	return name, version, nil
}

// Plan evaluates if the package behind the URL is already installed in the version of the package file.
//
// Package name and version are taken from the file name, so nothing is downloaded if the package is installed already.
// Only if the file name does not follow the naming convention the file is downloaded into 'workDir' and inspected.
//
// Returns the package and true if the package is installed in the requested version.
func Plan(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, format Format, entry string, workDir string) (*Package, bool, error) {
	if commandExecutor == nil {
		return nil, false, tracederrors.TracedErrorNil("commandExecutor")
	}

	fileName, err := FileName(ctx, entry)
	if err != nil {
		return nil, false, err
	}

	fileFormat, _ := FormatOfFileName(fileName)
	if fileFormat != format {
		return nil, false, tracederrors.TracedErrorf("The package URL '%s' is a '%s' package file but the package manager of this host needs '%s' package files.", entry, fileFormat, format)
	}

	pkg := &Package{URL: entry, FileName: fileName}

	var ok bool
	pkg.Name, pkg.Version, ok = ParseFileName(format, fileName)
	if !ok {
		logging.LogInfoByCtxf(ctx, "The file name '%s' does not contain name and version. Going to download the file to read them.", fileName)

		pkg.LocalPath, err = Download(ctx, commandExecutor, entry, fileName, workDir)
		if err != nil {
			return nil, false, err
		}

		pkg.Name, pkg.Version, err = inspectPackageFile(ctx, commandExecutor, format, pkg.LocalPath)
		if err != nil {
			return nil, false, err
		}
	}

	versions, err := installedVersions(ctx, commandExecutor, format, pkg.Name)
	if err != nil {
		return nil, false, err
	}

	for _, version := range versions {
		if StripEpoch(version) == StripEpoch(pkg.Version) {
			logging.LogInfoByCtxf(ctx, "Package '%s' version '%s' from '%s' is already installed.", pkg.Name, version, entry)
			return pkg, true, nil
		}
	}

	if len(versions) > 0 {
		logging.LogInfoByCtxf(ctx, "Package '%s' is installed in version '%v' but version '%s' is requested by '%s'.", pkg.Name, versions, pkg.Version, entry)
	} else {
		logging.LogInfoByCtxf(ctx, "Package '%s' from '%s' is not installed.", pkg.Name, entry)
	}

	return pkg, false, nil
}

// Install downloads the package file (if not done yet by Plan) into 'workDir' and installs it.
//
// The version of the file is the desired one: A different installed version, also a newer one, is replaced.
// Dependencies are resolved by the package manager using the configured repositories.
func Install(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, format Format, pkg *Package, workDir string, options InstallOptions) error {
	if commandExecutor == nil {
		return tracederrors.TracedErrorNil("commandExecutor")
	}

	if pkg == nil {
		return tracederrors.TracedErrorNil("pkg")
	}

	if pkg.LocalPath == "" {
		localPath, err := Download(ctx, commandExecutor, pkg.URL, pkg.FileName, workDir)
		if err != nil {
			return err
		}

		pkg.LocalPath = localPath
	}

	logging.LogInfoByCtxf(ctx, "Install package '%s' version '%s' from '%s' started.", pkg.Name, pkg.Version, pkg.URL)

	var command []string

	switch format {
	case FormatDeb:
		command = []string{"env", "DEBIAN_FRONTEND=noninteractive", "apt-get", "install", "-y", "--allow-downgrades"}
		if options.Force {
			command = append(command, "-o", "Dpkg::Options::=--force-overwrite", "--allow-change-held-packages")
		}
	case FormatPacman:
		command = []string{"pacman", "-U", "--noconfirm"}
		if options.Force {
			command = append(command, "--overwrite=*")
		}
	default:
		return tracederrors.TracedErrorf("Unknown package file format '%s'.", format)
	}

	command = append(command, pkg.LocalPath)

	if options.UseSudo {
		command = append([]string{"sudo"}, command...)
	}

	stdout, err := run(ctx, commandExecutor, command...)
	if err != nil {
		return tracederrors.TracedErrorf("Failed to install package '%s' from '%s': %w", pkg.Name, pkg.URL, err)
	}

	logging.LogInfoByCtx(ctx, stdout)

	logging.LogChangedByCtxf(ctx, "Installed package '%s' version '%s' from '%s'.", pkg.Name, pkg.Version, pkg.URL)

	return nil
}
