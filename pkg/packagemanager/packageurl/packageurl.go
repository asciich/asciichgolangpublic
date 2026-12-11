// Package packageurl contains the logic to install packages from the URL of a package file.
//
// See packagemanager.spec.md for the specification.
package packageurl

import (
	"context"
	"path"
	"regexp"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

// Format is the format of a package file.
type Format string

const (
	// Debian package files ('.deb'), installed using apt-get.
	FormatDeb Format = "deb"

	// Arch Linux package files ('.pkg.tar.*'), installed using 'pacman -U'.
	FormatPacman Format = "pacman"
)

// Allowed file names of package files. A file name never starts with '-' so it can't be read as option.
var fileNameRegex = regexp.MustCompile(`^[A-Za-z0-9._+~][A-Za-z0-9._+~-]*$`)

var pacmanSuffixRegex = regexp.MustCompile(`\.pkg\.tar(\.[a-z0-9]+)?$`)

// IsURL returns true if the entry is a package URL and not a package name.
func IsURL(entry string) bool {
	return strings.Contains(entry, "://")
}

// Split splits the entries into package names and package URLs. The order is kept.
func Split(entries []string) (names []string, urls []string) {
	for _, entry := range entries {
		if IsURL(entry) {
			urls = append(urls, entry)
		} else {
			names = append(names, entry)
		}
	}

	return names, urls
}

// FormatOfFileName returns the package file format of the given file name.
func FormatOfFileName(fileName string) (Format, bool) {
	if strings.HasSuffix(fileName, ".deb") {
		return FormatDeb, true
	}

	if pacmanSuffixRegex.MatchString(fileName) {
		return FormatPacman, true
	}

	return "", false
}

// FileName validates the package URL and returns the file name of the package file.
//
// Supported are 'https' URLs without credentials which point to a '.deb' or '.pkg.tar[.<compression>]' file.
func FileName(ctx context.Context, entry string) (string, error) {
	if strings.ContainsAny(entry, " \t\r\n") {
		return "", tracederrors.TracedErrorf("Package URL '%s' contains whitespace.", entry)
	}

	u, err := urlsutils.ParseUrl(ctx, entry, nil)
	if err != nil {
		return "", tracederrors.TracedErrorf("Package URL '%s' is invalid: %w", entry, err)
	}

	if u.Scheme != "https" {
		return "", tracederrors.TracedErrorf("Package URL '%s' is not supported: Only 'https' URLs are supported.", entry)
	}

	if u.Host == "" {
		return "", tracederrors.TracedErrorf("Package URL '%s' has no host.", entry)
	}

	if u.User != nil {
		return "", tracederrors.TracedErrorf("Package URL '%s' must not contain credentials.", entry)
	}

	if u.Path == "" || strings.HasSuffix(u.Path, "/") {
		return "", tracederrors.TracedErrorf("Package URL '%s' does not point to a package file.", entry)
	}

	fileName := path.Base(u.Path)

	if !fileNameRegex.MatchString(fileName) {
		return "", tracederrors.TracedErrorf("File name '%s' of the package URL '%s' contains unsupported characters.", fileName, entry)
	}

	_, ok := FormatOfFileName(fileName)
	if !ok {
		return "", tracederrors.TracedErrorf("File name '%s' of the package URL '%s' is not supported: It must end with '.deb' or '.pkg.tar[.<compression>]'.", fileName, entry)
	}

	return fileName, nil
}

// Validate returns an error if the entry is not a supported package URL.
func Validate(ctx context.Context, entry string) error {
	_, err := FileName(ctx, entry)
	return err
}

// ParseFileName reads the package name and version from the file name of a package file:
//   - deb:    <name>_<version>_<architecture>.deb
//   - pacman: <name>-<pkgver>-<pkgrel>-<architecture>.pkg.tar[.<compression>]
//
// Returns false if the file name does not follow this convention.
func ParseFileName(format Format, fileName string) (name string, version string, ok bool) {
	switch format {
	case FormatDeb:
		parts := strings.Split(strings.TrimSuffix(fileName, ".deb"), "_")
		if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
			return "", "", false
		}

		return parts[0], parts[1], true
	case FormatPacman:
		idx := strings.Index(fileName, ".pkg.tar")
		if idx <= 0 {
			return "", "", false
		}

		parts := strings.Split(fileName[:idx], "-")
		if len(parts) < 4 {
			return "", "", false
		}

		for _, part := range parts {
			if part == "" {
				return "", "", false
			}
		}

		pkgrel := parts[len(parts)-2]
		pkgver := parts[len(parts)-3]

		return strings.Join(parts[:len(parts)-3], "-"), pkgver + "-" + pkgrel, true
	}

	return "", "", false
}

// StripEpoch removes the epoch ('1:') of a package version.
// File names of package files do not contain the epoch.
func StripEpoch(version string) string {
	idx := strings.Index(version, ":")
	if idx < 0 {
		return version
	}

	return version[idx+1:]
}

// parseKeyValueLines parses lines like 'Key: value' or 'Key   : value' into a map.
// Only the first ':' of a line separates key and value, so versions with an epoch are kept.
func parseKeyValueLines(output string) map[string]string {
	ret := map[string]string{}

	for _, line := range strings.Split(output, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}

		if _, exists := ret[key]; !exists {
			ret[key] = strings.TrimSpace(value)
		}
	}

	return ret
}
