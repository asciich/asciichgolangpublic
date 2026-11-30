package packagemanager

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packagemanagergeneric"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packagemanageroptions"
)

// InstallPackages installs the given packages using the given command executor.
func InstallPackages(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string, options *packagemanageroptions.InstallPackageOptions) error {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return err
	}

	return packageManager.InstallPackages(ctx, packageNames, options)
}

// IsPackagesInstalled returns true when all given packages are installed on the system behind the given command executor.
func IsPackagesInstalled(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string) (bool, error) {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return false, err
	}

	return packageManager.IsPackagesInstalled(ctx, packageNames)
}

// IsPackageInstalled returns true when the given package is installed on the system behind the given command executor.
func IsPackageInstalled(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageName string) (bool, error) {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return false, err
	}

	return packageManager.IsPackageInstalled(ctx, packageName)
}

// IsPackagesUpdateAvailable returns true when an update is available for at least one of the given packages on the system behind the given command executor.
func IsPackagesUpdateAvailable(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string, options *packagemanageroptions.UpdateDatabaseOptions) (bool, error) {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return false, err
	}

	return packageManager.IsPackagesUpdateAvailable(ctx, packageNames, options)
}

// IsPackageUpdateAvailable returns true when an update is available for the given package on the system behind the given command executor.
func IsPackageUpdateAvailable(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageName string, options *packagemanageroptions.UpdateDatabaseOptions) (bool, error) {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return false, err
	}

	return packageManager.IsPackageUpdateAvailable(ctx, packageName, options)
}

// UpdateDatabase updates the package database/index using the given command executor.
func UpdateDatabase(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, options *packagemanageroptions.UpdateDatabaseOptions) error {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return err
	}

	return packageManager.UpdateDatabase(ctx, options)
}

// UpdatePackages updates the given packages using the given command executor.
func UpdatePackages(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string, options *packagemanageroptions.UpdatePackageOptions) error {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return err
	}

	return packageManager.UpdatePackages(ctx, packageNames, options)
}
