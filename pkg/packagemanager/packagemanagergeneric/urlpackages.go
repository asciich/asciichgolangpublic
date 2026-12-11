package packagemanagergeneric

import (
	"context"

	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packageurl"
	"github.com/asciich/asciichgolangpublic/pkg/packagemanager/packagemanageroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// urlPackageFormat returns the package file format supported by the detected package manager.
// 'yay' hosts use 'pacman -U' to install package files.
func (p *PackageManagerGeneric) urlPackageFormat() (packageurl.Format, error) {
	switch p.packageType {
	case PackageManagerAptGet:
		return packageurl.FormatDeb, nil
	case PackageManagerYay, PackageManagerPacman:
		return packageurl.FormatPacman, nil
	default:
		return "", tracederrors.TracedErrorf("unsupported package manager: %s", p.packageType)
	}
}

// validateURLs returns an error if a URL is not supported or its package file type does not match the detected package manager.
// Called before anything is changed.
func (p *PackageManagerGeneric) validateURLs(ctx context.Context, urls []string) error {
	if len(urls) == 0 {
		return nil
	}

	format, err := p.urlPackageFormat()
	if err != nil {
		return err
	}

	for _, entry := range urls {
		fileName, err := packageurl.FileName(ctx, entry)
		if err != nil {
			return err
		}

		fileFormat, _ := packageurl.FormatOfFileName(fileName)
		if fileFormat != format {
			return tracederrors.TracedErrorf("The package URL '%s' is a '%s' package file but the package manager '%s' of this host needs '%s' package files.", entry, fileFormat, p.packageType, format)
		}
	}

	return nil
}

// rejectURLs returns an error if one of the entries is a package URL.
// Used by the functions which do not support package URLs.
func rejectURLs(entries ...string) error {
	for _, entry := range entries {
		if packageurl.IsURL(entry) {
			return tracederrors.TracedErrorf("Package URL '%s' is not supported by this function. Package URLs are only supported to install packages and to check if they are installed.", entry)
		}
	}

	return nil
}

// areURLPackagesInstalled returns true if all packages behind the URLs are installed in the version of the package file.
// Nothing is downloaded, except for package files whose file name does not contain name and version.
func (p *PackageManagerGeneric) areURLPackagesInstalled(ctx context.Context, urls []string) (bool, error) {
	commandExecutor, err := p.GetCommandExecutor()
	if err != nil {
		return false, err
	}

	format, err := p.urlPackageFormat()
	if err != nil {
		return false, err
	}

	workDir, err := packageurl.NewWorkDir(ctx, commandExecutor)
	if err != nil {
		return false, err
	}
	defer packageurl.RemoveWorkDir(ctx, commandExecutor, workDir)

	for _, entry := range urls {
		_, installed, err := packageurl.Plan(ctx, commandExecutor, format, entry, workDir)
		if err != nil {
			return false, err
		}

		if !installed {
			return false, nil
		}
	}

	return true, nil
}

// installURLPackages installs the packages behind the URLs which are not installed in the version of the package file yet.
func (p *PackageManagerGeneric) installURLPackages(ctx context.Context, urls []string, options *packagemanageroptions.InstallPackageOptions) error {
	if options == nil {
		options = new(packagemanageroptions.InstallPackageOptions)
	}

	commandExecutor, err := p.GetCommandExecutor()
	if err != nil {
		return err
	}

	format, err := p.urlPackageFormat()
	if err != nil {
		return err
	}

	workDir, err := packageurl.NewWorkDir(ctx, commandExecutor)
	if err != nil {
		return err
	}
	defer packageurl.RemoveWorkDir(ctx, commandExecutor, workDir)

	pending := []*packageurl.Package{}
	for _, entry := range urls {
		pkg, installed, err := packageurl.Plan(ctx, commandExecutor, format, entry, workDir)
		if err != nil {
			return err
		}

		if !installed {
			pending = append(pending, pkg)
		}
	}

	if len(pending) == 0 {
		return nil
	}

	if options.UpdateDatabaseFirst {
		err = p.UpdateDatabase(ctx, &packagemanageroptions.UpdateDatabaseOptions{UseSudo: options.UseSudo})
		if err != nil {
			return err
		}
	}

	for _, pkg := range pending {
		err = packageurl.Install(
			ctx,
			commandExecutor,
			format,
			pkg,
			workDir,
			packageurl.InstallOptions{Force: options.Force, UseSudo: options.UseSudo},
		)
		if err != nil {
			return err
		}
	}

	return nil
}
