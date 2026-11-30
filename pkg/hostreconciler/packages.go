package hostreconciler

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packagemanageroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/userutils"
)

// checkPackagesPrivileges returns an error if packages are to be installed but the current process has no root privileges.
// Nothing is checked if no package is configured.
// Called before any change is applied, so the host is never left in a half applied state.
func checkPackagesPrivileges(ctx context.Context, packagesConfig *PackagesConfig) error {
	if packagesConfig == nil {
		return tracederrors.TracedErrorNil("packagesConfig")
	}

	if !packagesConfig.hasActions() {
		return nil
	}

	isRoot, err := userutils.IsRunningAsRoot(ctx)
	if err != nil {
		return err
	}

	if !isRoot {
		return tracederrors.TracedError("Root privileges are required to install system packages ('packages.system.install' is not empty).")
	}

	return nil
}

// reconcilePackages installs the missing packages of 'packages.system.install'
// using the detected system-wide package manager of the host.
//
// The entries are package names or 'https' URLs of package files (see the packagemanager package):
//   - Already installed packages are detected first. For URLs the package name and version are taken
//     from the file name, so nothing is downloaded if the package is installed already.
//   - The package index is refreshed only if at least one package is missing.
//   - Only missing packages are installed: first the packages given by name, then the package files.
//
// Nothing is done if every package is already installed (idempotent).
func reconcilePackages(ctx context.Context, packagesConfig *PackagesConfig) error {
	if packagesConfig == nil {
		return tracederrors.TracedErrorNil("packagesConfig")
	}

	if !packagesConfig.hasActions() {
		return nil
	}

	entries := packagesConfig.System.Install

	logging.LogInfoByCtxf(ctx, "Reconcile '%d' system packages started.", len(entries))

	commandExecutor := commandexecutorexecoo.Exec()

	installed, err := packagemanager.IsPackagesInstalled(ctx, commandExecutor, entries)
	if err != nil {
		return err
	}

	if installed {
		logging.LogInfoByCtxf(ctx, "Reconcile system packages finished. All packages are already installed.")
		return nil
	}

	// The index is only refreshed if something is missing, so a run with nothing to do needs no network.
	err = packagemanager.UpdateDatabase(ctx, commandExecutor, &packagemanageroptions.UpdateDatabaseOptions{})
	if err != nil {
		return err
	}

	err = packagemanager.InstallPackages(ctx, commandExecutor, entries, &packagemanageroptions.InstallPackageOptions{})
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Reconcile system packages finished.")

	return nil
}
