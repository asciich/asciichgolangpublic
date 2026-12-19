package aiutils

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const extractSeparatorLine = "----------"

// A file found in a knowledge file.
type extractedFile struct {
	path    string
	content string
}

// ExtractKnowledgeFileToFiles is the opposite of ConcatFilesToKnowledgeFile.
//
// It parses the knowledge string and writes every file to the path given in its block.
// The paths are used exactly as given: they are not resolved or rebased.
//
// The content of a file is everything between the 'start' and the 'end' line.
// Missing parent directories are created. Existing files are overwritten.
// A file which already has the desired content is not written again.
//
// The whole input is parsed and validated before anything is written.
// If writing fails midway, already written files are not rolled back.
//
// It returns the paths of the files in the order of the blocks.
// On a failure while writing it returns the paths handled so far together with the error.
func ExtractKnowledgeFileToFiles(ctx context.Context, knowledge string) ([]string, error) {
	if knowledge == "" {
		return nil, tracederrors.TracedErrorEmptyString("knowledge")
	}

	logging.LogInfoByCtxf(ctx, "Extract knowledge file to files started.")

	// Parse and validate everything first, so nothing is written on invalid input.
	files, err := parseKnowledgeFile(knowledge)
	if err != nil {
		return nil, err
	}

	err = checkExtractTargets(files)
	if err != nil {
		return nil, err
	}

	ret := []string{}
	for _, file := range files {
		err = ctx.Err()
		if err != nil {
			return ret, tracederrors.TracedErrorf(
				"Extract knowledge file to files stopped after '%d' of '%d' files because the context is done: %w",
				len(ret), len(files), err,
			)
		}

		err = writeExtractedFile(ctx, file)
		if err != nil {
			return ret, err
		}

		ret = append(ret, file.path)
	}

	logging.LogInfoByCtxf(ctx, "Extract knowledge file to files finished. Extracted '%d' files.", len(ret))

	return ret, nil
}

func parseKnowledgeFile(knowledge string) ([]extractedFile, error) {
	ret := []extractedFile{}

	pos := 0
	for pos < len(knowledge) {
		line, next := extractReadLine(knowledge, pos)

		if strings.TrimSpace(line) == "" {
			pos = next
			continue
		}

		if line != extractSeparatorLine {
			return nil, tracederrors.TracedErrorf(
				"Unexpected text outside of a block in line '%d': '%s'",
				extractLineNumber(knowledge, pos), line,
			)
		}

		file, after, err := parseKnowledgeBlock(knowledge, next)
		if err != nil {
			return nil, err
		}

		ret = append(ret, file)
		pos = after
	}

	if len(ret) == 0 {
		return nil, tracederrors.TracedError("The knowledge contains no block.")
	}

	return ret, nil
}

// Parses a block. pos points to the line after the separator line.
// Returns the file and the position after the end line.
func parseKnowledgeBlock(knowledge string, pos int) (extractedFile, int, error) {
	path, pos, err := extractReadPrefixedLine(knowledge, pos, "path: ")
	if err != nil {
		return extractedFile{}, 0, err
	}

	if path == "" {
		return extractedFile{}, 0, tracederrors.TracedErrorf(
			"Malformed block: the path in line '%d' is empty.",
			extractLineNumber(knowledge, pos)-1,
		)
	}

	// The date is required but its value is ignored.
	_, pos, err = extractReadPrefixedLine(knowledge, pos, "date: ")
	if err != nil {
		return extractedFile{}, 0, err
	}

	startLine := "----- " + path + " start -----"
	endLine := "----- " + path + " end -----"

	if pos >= len(knowledge) {
		return extractedFile{}, 0, tracederrors.TracedErrorf("Malformed block for path '%s': start line is missing.", path)
	}

	line, pos := extractReadLine(knowledge, pos)
	if line != startLine {
		return extractedFile{}, 0, tracederrors.TracedErrorf(
			"Malformed block for path '%s': expected start line '%s' in line '%d' but got '%s'.",
			path, startLine, extractLineNumber(knowledge, pos)-1, line,
		)
	}

	contentStart := pos
	for pos < len(knowledge) {
		lineStart := pos

		line, pos = extractReadLine(knowledge, pos)
		if line == endLine {
			return extractedFile{path: path, content: knowledge[contentStart:lineStart]}, pos, nil
		}
	}

	return extractedFile{}, 0, tracederrors.TracedErrorf("Malformed block for path '%s': end line '%s' is missing.", path, endLine)
}

// Reads the line starting at pos and returns it without the newline together with the position of the next line.
func extractReadLine(s string, pos int) (string, int) {
	i := strings.IndexByte(s[pos:], '\n')
	if i < 0 {
		return s[pos:], len(s)
	}

	return s[pos : pos+i], pos + i + 1
}

// Reads a line which must start with prefix. Returns the rest of the line and the position of the next line.
func extractReadPrefixedLine(s string, pos int, prefix string) (string, int, error) {
	if pos >= len(s) {
		return "", 0, tracederrors.TracedErrorf("Malformed block: line starting with '%s' is missing. End of input reached.", prefix)
	}

	line, next := extractReadLine(s, pos)
	if !strings.HasPrefix(line, prefix) {
		return "", 0, tracederrors.TracedErrorf(
			"Malformed block: expected a line starting with '%s' in line '%d' but got '%s'.",
			prefix, extractLineNumber(s, pos), line,
		)
	}

	return strings.TrimPrefix(line, prefix), next, nil
}

func extractLineNumber(s string, pos int) int {
	return strings.Count(s[:pos], "\n") + 1
}

// Validates the targets before anything is written.
func checkExtractTargets(files []extractedFile) error {
	seen := map[string]struct{}{}

	for _, file := range files {
		cleaned := filepath.Clean(file.path)

		_, found := seen[cleaned]
		if found {
			return tracederrors.TracedErrorf("The path '%s' appears in more than one block.", file.path)
		}
		seen[cleaned] = struct{}{}

		info, err := os.Stat(file.path)
		if err == nil {
			if info.IsDir() {
				return tracederrors.TracedErrorf("The path '%s' is a directory. Unable to write a file there.", file.path)
			}
			continue
		}

		if !errors.Is(err, fs.ErrNotExist) {
			return tracederrors.TracedErrorf("Unable to check path '%s': %w", file.path, err)
		}
	}

	return nil
}

func writeExtractedFile(ctx context.Context, file extractedFile) error {
	existing, err := os.ReadFile(file.path)
	if err == nil {
		if string(existing) == file.content {
			logging.LogInfoByCtxf(ctx, "File '%s' already has the desired content.", file.path)
			return nil
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return tracederrors.TracedErrorf("Unable to read existing file '%s': %w", file.path, err)
	}

	parent := filepath.Dir(file.path)
	if parent != "." {
		err = nativefiles.CreateDirectory(ctx, parent, &filesoptions.CreateOptions{})
		if err != nil {
			return err
		}
	}

	err = os.WriteFile(file.path, []byte(file.content), 0o644)
	if err != nil {
		return tracederrors.TracedErrorf("Unable to write file '%s': %w", file.path, err)
	}

	logging.LogChangedByCtxf(ctx, "Wrote file '%s' from knowledge file.", file.path)

	return nil
}
