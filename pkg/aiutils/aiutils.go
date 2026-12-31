package aiutils

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const blockSeparator = "----------"

// Concat the given files into one string.
// The generated output can be given to an AI as knowledge.
//
// Every entry in sourcePaths is either:
//   - a file: The file is included.
//   - a directory: All files in the directory are listed recursively and included.
//
// The files are included in the order of sourcePaths.
// The files found in a directory are sorted alphabetically.
// A file which is reached more than once is included only once.
//
// Every file is written as:
//
//	----------
//	path: <path>
//	date: <timestamp of the function call, RFC 3339>
//	----- <path> start -----
//	<content>
//	----- <path> end -----
//
// If the content does not end with a newline, one is added before the end line.
func ConcatFilesToKnowledgeFile(ctx context.Context, sourcePaths []string) (string, error) {
	if len(sourcePaths) == 0 {
		return "", tracederrors.TracedErrorf("sourcePaths is empty")
	}

	logging.LogInfoByCtxf(ctx, "Concat files to knowledge file started. Source paths: %v", sourcePaths)

	// Collect and validate everything first, so nothing is read if one source path is invalid.
	files, err := collectFiles(ctx, sourcePaths)
	if err != nil {
		return "", err
	}

	// One timestamp for all files of this call.
	date := time.Now().Format(time.RFC3339)

	ret := new(strings.Builder)
	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			return "", tracederrors.TracedErrorf("Unable to read file '%s': %w", f, err)
		}

		fmt.Fprintf(ret, "%s\npath: %s\ndate: %s\n----- %s start -----\n", blockSeparator, f, date, f)
		ret.Write(content)
		if len(content) > 0 && content[len(content)-1] != '\n' {
			ret.WriteString("\n")
		}
		fmt.Fprintf(ret, "----- %s end -----\n", f)

		logging.LogInfoByCtxf(ctx, "Added file %s.", f)
	}

	logging.LogInfoByCtxf(ctx, "Concat files to knowledge file finished. Included %d files.", len(files))

	return ret.String(), nil
}

// Resolves the source paths to the list of files to include.
// Directories are expanded recursively. Duplicates are removed, the first occurrence wins.
func collectFiles(ctx context.Context, sourcePaths []string) ([]string, error) {
	ret := []string{}
	seen := map[string]struct{}{}

	add := func(path string) {
		key := filepath.Clean(path)
		if _, alreadyIncluded := seen[key]; alreadyIncluded {
			return
		}

		seen[key] = struct{}{}
		ret = append(ret, path)
	}

	for _, sourcePath := range sourcePaths {
		if sourcePath == "" {
			return nil, tracederrors.TracedErrorEmptyString("sourcePath")
		}

		info, err := os.Stat(sourcePath)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Unable to access source path '%s': %w", sourcePath, err)
		}

		if !info.IsDir() {
			add(sourcePath)
			continue
		}

		// ListFiles returns the paths prefixed with sourcePath, sorted alphabetically,
		// and fails if the directory contains no files.
		filesInDir, err := nativefiles.ListFiles(ctx, sourcePath, &parameteroptions.ListFileOptions{})
		if err != nil {
			return nil, err
		}

		for _, f := range filesInDir {
			add(f)
		}
	}

	return ret, nil
}
