package nativefiles

import (
	"context"
	"os"
	"path/filepath"

	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/datatypes/slicesutils"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/pathsutils"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// List all files in the given directory 'path'.
//
// Symlinks to files are returned as files.
// Symlinks to directories are followed and the files inside are returned
// with the path of the symlink as prefix.
// Symlinks pointing to a directory which is currently being listed (loops) are skipped.
func ListFiles(ctx context.Context, path string, listOptions *parameteroptions.ListFileOptions) ([]string, error) {
	return listFiles(ctx, path, listOptions, map[string]struct{}{})
}

// Returns the absolute path with all symlinks resolved.
func getRealAbsolutePath(path string) (string, error) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", err
	}

	return filepath.Abs(resolved)
}

// Lists the files of the directory a symlink points to.
// The returned paths are prefixed with 'symlinkPath'.
// The filters of the caller are NOT applied here, they are applied once on the complete list.
func listSymlinkedDirectory(ctx context.Context, symlinkPath string, ancestors map[string]struct{}) ([]string, error) {
	realPath, err := getRealAbsolutePath(symlinkPath)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to resolve symlink '%s': %w", symlinkPath, err)
	}

	if _, isLoop := ancestors[realPath]; isLoop {
		logging.LogInfoByCtxf(ctx, "Skip symlink '%s': it points to '%s' which is already being listed (symlink loop).", symlinkPath, realPath)
		return nil, nil
	}

	files, err := listFiles(
		contextutils.WithSilent(ctx),
		realPath,
		&parameteroptions.ListFileOptions{
			ReturnRelativePaths: true,
			// An empty symlinked directory must not make the whole listing fail.
			AllowEmptyListIfNoFileIsFound: true,
		},
		ancestors,
	)
	if err != nil {
		return nil, err
	}

	ret := make([]string, 0, len(files))
	for _, f := range files {
		ret = append(ret, filepath.Join(symlinkPath, f))
	}

	return ret, nil
}

func listFiles(ctx context.Context, path string, listOptions *parameteroptions.ListFileOptions, ancestors map[string]struct{}) ([]string, error) {
	if path == "" {
		return nil, tracederrors.TracedErrorEmptyString("path")
	}

	if listOptions == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	listOptions = listOptions.GetDeepCopy()
	listOptions.OnlyFiles = true

	// Remember the directory we are currently listing to detect symlink loops.
	// If the path doesn't exist this fails, the error is reported below when reading the directory.
	realPath, err := getRealAbsolutePath(path)
	if err == nil {
		ancestors[realPath] = struct{}{}
		defer delete(ancestors, realPath)
	}

	filePathList := []string{}

	if listOptions.NonRecursive {
		// Non-recursive listing using ReadDir
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Unable to read directory '%s': %w", path, err)
		}

		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}

			entryPath := filepath.Join(path, entry.Name())

			isSymlinkToDirectory, err := IsSymlinkToDirectory(contextutils.WithSilent(ctx), entryPath)
			if err != nil {
				return nil, err
			}

			if isSymlinkToDirectory {
				toExtend, err := listSymlinkedDirectory(ctx, entryPath, ancestors)
				if err != nil {
					return nil, err
				}

				filePathList = append(filePathList, toExtend...)
			} else {
				filePathList = append(filePathList, entryPath)
			}
		}
	} else {
		// Recursive listing using Walk
		err := filepath.Walk(
			path,
			func(currentPath string, info os.FileInfo, err error) error {
				if err != nil {
					return err
				}

				if info.IsDir() {
					return nil
				}

				isSymlinkToDirectory, err := IsSymlinkToDirectory(contextutils.WithSilent(ctx), currentPath)
				if err != nil {
					return err
				}

				if isSymlinkToDirectory {
					toExtend, err := listSymlinkedDirectory(ctx, currentPath, ancestors)
					if err != nil {
						return err
					}

					filePathList = append(filePathList, toExtend...)
				} else {
					filePathList = append(filePathList, currentPath)
				}
				return nil
			},
		)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Unable to filepath.Walk: '%w'", err)
		}
	}

	filePathList = slicesutils.RemoveEmptyStrings(filePathList)
	numberOfFilesBeforeFilter := len(filePathList)

	filePathList, err = pathsutils.FilterPaths(filePathList, listOptions)
	if err != nil {
		return nil, err
	}

	if listOptions.ReturnRelativePaths {
		// filepath.Rel works for absolute and relative 'path'.
		// pathsutils.GetRelativePathsTo only supports absolute paths.
		relativePaths := make([]string, 0, len(filePathList))
		for _, f := range filePathList {
			relative, err := filepath.Rel(path, f)
			if err != nil {
				return nil, tracederrors.TracedErrorf("Unable to get '%s' relative to '%s': %w", f, path, err)
			}

			if relative == "." {
				// 'path' itself is a file.
				continue
			}

			relativePaths = append(relativePaths, relative)
		}
		filePathList = relativePaths
	}

	filePathList = slicesutils.SortStringSliceAndRemoveEmpty(filePathList)

	if len(filePathList) <= 0 {
		if !listOptions.AllowEmptyListIfNoFileIsFound {
			if numberOfFilesBeforeFilter > 0 {
				return nil, tracederrors.TracedErrorf(
					"No files in '%s' left after filtering: %d file(s) found but none passed the filter (match basename pattern: %v, exclude basename pattern: %v, exclude whole path pattern: %v)",
					path,
					numberOfFilesBeforeFilter,
					listOptions.MatchBasenamePattern,
					listOptions.ExcludeBasenamePattern,
					listOptions.ExcludePatternWholepath,
				)
			}

			return nil, tracederrors.TracedErrorf("No files in '%s' found", path)
		}
	}

	return filePathList, nil
}
