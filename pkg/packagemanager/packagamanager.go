package packagemanager

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packagemanagergeneric"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packagemanageroptions"
)

// InstallPackages installs the given packages using the given command executor.
//
// The entries are package names or 'https' URLs of package files ('.deb' or '.pkg.tar.*').
// See packagemanager.spec.md for the details.
func InstallPackages(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string, options *packagemanageroptions.InstallPackageOptions) error {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return err
	}

	return packageManager.InstallPackages(ctx, packageNames, options)
}

// IsPackagesInstalled returns true when all given packages are installed on the system behind the given command executor.
//
// The entries are package names or 'https' URLs of package files.
// A package file counts as installed if the package is installed in the version of the file.
func IsPackagesInstalled(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string) (bool, error) {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return false, err
	}

	return packageManager.IsPackagesInstalled(ctx, packageNames)
}

// IsPackageInstalled returns true when the given package is installed on the system behind the given command executor.
//
// The entry is a package name or an 'https' URL of a package file.
func IsPackageInstalled(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageName string) (bool, error) {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return false, err
	}

	return packageManager.IsPackageInstalled(ctx, packageName)
}

// IsPackagesUpdateAvailable returns true when an update is available for at least one of the given packages on the system behind the given command executor.
// Package URLs are not supported.
func IsPackagesUpdateAvailable(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string, options *packagemanageroptions.UpdateDatabaseOptions) (bool, error) {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return false, err
	}

	return packageManager.IsPackagesUpdateAvailable(ctx, packageNames, options)
}

// IsPackageUpdateAvailable returns true when an update is available for the given package on the system behind the given command executor.
// Package URLs are not supported.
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
// Package URLs are not supported.
func UpdatePackages(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor, packageNames []string, options *packagemanageroptions.UpdatePackageOptions) error {
	packageManager, err := packagemanagergeneric.NewPackageManagerGeneric(ctx, commandExecutor)
	if err != nil {
		return err
	}

	return packageManager.UpdatePackages(ctx, packageNames, options)
}
