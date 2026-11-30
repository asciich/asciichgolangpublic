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
//   - Already installed packages are detected first (offline check).
//   - The package index is refreshed only if at least one package is missing.
//   - Only the missing packages are installed.
//
// Nothing is done if every package is already installed (idempotent).
func reconcilePackages(ctx context.Context, packagesConfig *PackagesConfig) error {
	if packagesConfig == nil {
		return tracederrors.TracedErrorNil("packagesConfig")
	}

	if !packagesConfig.hasActions() {
		return nil
	}

	logging.LogInfoByCtxf(ctx, "Reconcile '%d' system packages started.", len(packagesConfig.System.Install))

	commandExecutor := commandexecutorexecoo.Exec()

	missing := []string{}
	for _, name := range packagesConfig.System.Install {
		installed, err := packagemanager.IsPackageInstalled(ctx, commandExecutor, name)
		if err != nil {
			return err
		}

		if installed {
			logging.LogInfoByCtxf(ctx, "Package '%s' is already installed.", name)
			continue
		}

		missing = append(missing, name)
	}

	if len(missing) == 0 {
		logging.LogInfoByCtxf(ctx, "Reconcile system packages finished. All packages are already installed.")
		return nil
	}

	logging.LogInfoByCtxf(ctx, "Missing packages to install: '%v'.", missing)

	// The index is only refreshed if something is missing, so a run with nothing to do needs no network.
	err := packagemanager.UpdateDatabase(ctx, commandExecutor, &packagemanageroptions.UpdateDatabaseOptions{})
	if err != nil {
		return err
	}

	err = packagemanager.InstallPackages(ctx, commandExecutor, missing, &packagemanageroptions.InstallPackageOptions{})
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Reconcile system packages finished. Installed '%d' packages.", len(missing))

	return nil
}
