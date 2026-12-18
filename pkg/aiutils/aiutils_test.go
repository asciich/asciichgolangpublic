package aiutils_test

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/tempfiles"
)

const datePlaceholder = "<DATE>"

var dateLineRegex = regexp.MustCompile(`(?m)^date: (.*)$`)

func testCtx() context.Context {
	return contextutils.WithSilent(context.Background())
}

// Creates a temporary directory which is removed when the test is finished.
func newTempDir(t *testing.T) string {
	t.Helper()

	ctx := testCtx()
	dir, err := tempfiles.CreateTempDir(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = nativefiles.Delete(ctx, dir, &filesoptions.DeleteOptions{}) })

	return dir
}

// Ensures the directory 'rel' (and all its parents) below 'base' exists.
func ensureDir(t *testing.T, base string, rel string) {
	t.Helper()

	current := base
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if part == "" || part == "." {
			continue
		}

		current = filepath.Join(current, part)
		require.NoError(t, nativefiles.CreateDirectory(testCtx(), current, &filesoptions.CreateOptions{}))
	}
}

// Writes the file 'rel' below 'base' with the given content and returns its full path.
func writeFile(t *testing.T, base string, rel string, content string) string {
	t.Helper()

	ensureDir(t, base, filepath.Dir(rel))

	full := filepath.Join(base, rel)
	require.NoError(t, os.WriteFile(full, []byte(content), 0o644))

	return full
}

// The block the spec requires for one file.
// 'content' must already end with a newline (or be empty).
func expectedBlock(path string, content string) string {
	return "----------\n" +
		"path: " + path + "\n" +
		"date: " + datePlaceholder + "\n" +
		"----- " + path + " start -----\n" +
		content +
		"----- " + path + " end -----\n"
}

// Validates all date lines and replaces them by datePlaceholder.
// Every date must be a RFC 3339 timestamp between 'notBefore' and now, and all dates must be identical.
func validateAndNormalizeDates(t *testing.T, output string, notBefore time.Time) string {
	t.Helper()

	matches := dateLineRegex.FindAllStringSubmatch(output, -1)
	require.NotEmpty(t, matches, "output contains no date line")

	for _, m := range matches {
		parsed, err := time.Parse(time.RFC3339, m[1])
		require.NoError(t, err, "date '%s' is not RFC 3339", m[1])
		require.False(t, parsed.Before(notBefore), "date '%s' is before the function call", m[1])
		require.False(t, parsed.After(time.Now()), "date '%s' is in the future", m[1])
		require.Equal(t, matches[0][1], m[1], "all files of one call must have the same date")
	}

	return dateLineRegex.ReplaceAllString(output, "date: "+datePlaceholder)
}

// Calls ConcatFilesToKnowledgeFile, expects no error and returns the output with normalized dates.
func concat(t *testing.T, sourcePaths ...string) string {
	t.Helper()

	notBefore := time.Now().Truncate(time.Second)
	output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), sourcePaths)
	require.NoError(t, err)

	return validateAndNormalizeDates(t, output, notBefore)
}

func TestConcatFilesToKnowledgeFile_Files(t *testing.T) {
	t.Run("example of the spec", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "hello world\n")
		b := writeFile(t, dir, "b.txt", "this is the content of b.txt\n")

		output := concat(t, a, b)

		require.Equal(t,
			expectedBlock(a, "hello world\n")+expectedBlock(b, "this is the content of b.txt\n"),
			output,
		)
	})

	t.Run("single file", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "hello world\n")

		require.Equal(t, expectedBlock(a, "hello world\n"), concat(t, a))
	})

	t.Run("order of sourcePaths is kept", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "a\n")
		b := writeFile(t, dir, "b.txt", "b\n")

		require.Equal(t,
			expectedBlock(b, "b\n")+expectedBlock(a, "a\n"),
			concat(t, b, a),
		)
	})

	t.Run("multi line content is kept unchanged", func(t *testing.T) {
		dir := newTempDir(t)
		content := "line 1\n\nline 3\n  indented\n"
		a := writeFile(t, dir, "a.txt", content)

		require.Equal(t, expectedBlock(a, content), concat(t, a))
	})

	t.Run("content without trailing newline gets a newline before the end line", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "no newline at the end")

		require.Equal(t, expectedBlock(a, "no newline at the end\n"), concat(t, a))
	})

	t.Run("content with trailing newline gets no additional newline", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "with newline\n")

		output := concat(t, a)
		require.Equal(t, expectedBlock(a, "with newline\n"), output)
		require.NotContains(t, output, "with newline\n\n")
	})

	t.Run("empty file", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "")

		require.Equal(t, expectedBlock(a, ""), concat(t, a))
	})

	t.Run("path is written as given by the caller", func(t *testing.T) {
		dir := newTempDir(t)
		writeFile(t, dir, "sub/a.txt", "a\n")
		t.Chdir(dir)

		relative := filepath.Join("sub", "a.txt")
		require.Equal(t, expectedBlock(relative, "a\n"), concat(t, relative))
	})
}

func TestConcatFilesToKnowledgeFile_Date(t *testing.T) {
	t.Run("date is the current time in RFC 3339", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "a\n")

		notBefore := time.Now().Truncate(time.Second)
		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{a})
		require.NoError(t, err)

		validateAndNormalizeDates(t, output, notBefore)
	})

	t.Run("all files of one call have the same date", func(t *testing.T) {
		dir := newTempDir(t)
		var sources []string
		for _, name := range []string{"a.txt", "b.txt", "c.txt", "d.txt"} {
			sources = append(sources, writeFile(t, dir, name, name+"\n"))
		}

		notBefore := time.Now().Truncate(time.Second)
		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), sources)
		require.NoError(t, err)

		// Fails if one of the four dates differs.
		validateAndNormalizeDates(t, output, notBefore)
		require.Len(t, dateLineRegex.FindAllString(output, -1), 4)
	})
}

func TestConcatFilesToKnowledgeFile_Directories(t *testing.T) {
	t.Run("files of a directory are included recursively and sorted", func(t *testing.T) {
		dir := newTempDir(t)
		writeFile(t, dir, "b.txt", "b\n")
		writeFile(t, dir, "a.txt", "a\n")
		writeFile(t, dir, "sub/c.txt", "c\n")
		writeFile(t, dir, "sub/deeper/d.txt", "d\n")

		output := concat(t, dir)

		require.Equal(t,
			expectedBlock(filepath.Join(dir, "a.txt"), "a\n")+
				expectedBlock(filepath.Join(dir, "b.txt"), "b\n")+
				expectedBlock(filepath.Join(dir, "sub/c.txt"), "c\n")+
				expectedBlock(filepath.Join(dir, "sub/deeper/d.txt"), "d\n"),
			output,
		)
	})

	t.Run("directory containing only subdirectories", func(t *testing.T) {
		// Same layout as 'cmd/' in the repository: no files directly in the directory.
		dir := newTempDir(t)
		writeFile(t, dir, "cmd/app/main.go", "package main\n")

		output := concat(t, filepath.Join(dir, "cmd"))

		require.Equal(t,
			expectedBlock(filepath.Join(dir, "cmd/app/main.go"), "package main\n"),
			output,
		)
	})

	t.Run("relative directory path is used as prefix", func(t *testing.T) {
		dir := newTempDir(t)
		writeFile(t, dir, "cmd/app/main.go", "package main\n")
		writeFile(t, dir, "cmd/app/cmd/root.go", "package cmd\n")
		writeFile(t, dir, "README.md", "readme\n")
		t.Chdir(dir)

		output := concat(t, "cmd")

		require.Equal(t,
			expectedBlock(filepath.Join("cmd", "app", "cmd", "root.go"), "package cmd\n")+
				expectedBlock(filepath.Join("cmd", "app", "main.go"), "package main\n"),
			output,
		)
		require.NotContains(t, output, "README.md")
	})

	t.Run("directories and files in the order of sourcePaths", func(t *testing.T) {
		dir := newTempDir(t)
		single := writeFile(t, dir, "z-single.txt", "single\n")
		writeFile(t, dir, "docs/b.txt", "b\n")
		writeFile(t, dir, "docs/a.txt", "a\n")
		last := writeFile(t, dir, "a-last.txt", "last\n")

		output := concat(t, single, filepath.Join(dir, "docs"), last)

		require.Equal(t,
			expectedBlock(single, "single\n")+
				expectedBlock(filepath.Join(dir, "docs/a.txt"), "a\n")+
				expectedBlock(filepath.Join(dir, "docs/b.txt"), "b\n")+
				expectedBlock(last, "last\n"),
			output,
		)
	})

	t.Run("two directories", func(t *testing.T) {
		dir := newTempDir(t)
		writeFile(t, dir, "two/a.txt", "two\n")
		writeFile(t, dir, "one/a.txt", "one\n")

		output := concat(t, filepath.Join(dir, "two"), filepath.Join(dir, "one"))

		require.Equal(t,
			expectedBlock(filepath.Join(dir, "two/a.txt"), "two\n")+
				expectedBlock(filepath.Join(dir, "one/a.txt"), "one\n"),
			output,
		)
	})
}

func TestConcatFilesToKnowledgeFile_Duplicates(t *testing.T) {
	t.Run("same file twice is included once", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "a\n")

		require.Equal(t, expectedBlock(a, "a\n"), concat(t, a, a))
	})

	t.Run("same file written differently is included once and the first path wins", func(t *testing.T) {
		dir := newTempDir(t)
		writeFile(t, dir, "a.txt", "a\n")
		t.Chdir(dir)

		require.Equal(t, expectedBlock("a.txt", "a\n"), concat(t, "a.txt", "./a.txt"))
	})

	t.Run("same directory twice is included once", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "a\n")

		require.Equal(t, expectedBlock(a, "a\n"), concat(t, dir, dir))
	})

	t.Run("file listed explicitly and again by its directory", func(t *testing.T) {
		dir := newTempDir(t)
		writeFile(t, dir, "sub/a.txt", "a\n")
		b := writeFile(t, dir, "sub/b.txt", "b\n")

		output := concat(t, b, filepath.Join(dir, "sub"))

		// b.txt stays at its first position and is not repeated.
		require.Equal(t,
			expectedBlock(b, "b\n")+expectedBlock(filepath.Join(dir, "sub/a.txt"), "a\n"),
			output,
		)
	})
}

func TestConcatFilesToKnowledgeFile_Errors(t *testing.T) {
	t.Run("nil sourcePaths", func(t *testing.T) {
		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), nil)
		require.Error(t, err)
		require.Empty(t, output)
	})

	t.Run("empty sourcePaths", func(t *testing.T) {
		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{})
		require.Error(t, err)
		require.Empty(t, output)
	})

	t.Run("empty string as source path", func(t *testing.T) {
		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{""})
		require.Error(t, err)
		require.Empty(t, output)
	})

	t.Run("empty string among valid source paths", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "a\n")

		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{a, ""})
		require.Error(t, err)
		require.Empty(t, output)
	})

	t.Run("source path does not exist", func(t *testing.T) {
		dir := newTempDir(t)

		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{filepath.Join(dir, "does-not-exist.txt")})
		require.Error(t, err)
		require.Empty(t, output)
	})

	t.Run("one of several source paths does not exist", func(t *testing.T) {
		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "a\n")

		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{a, filepath.Join(dir, "does-not-exist.txt")})
		require.Error(t, err)
		require.Empty(t, output, "no partial output must be returned on error")
	})

	t.Run("directory without files", func(t *testing.T) {
		dir := newTempDir(t)

		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{dir})
		require.Error(t, err)
		require.Empty(t, output)
	})

	t.Run("directory with only empty subdirectories", func(t *testing.T) {
		dir := newTempDir(t)
		ensureDir(t, dir, "sub/deeper")

		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{dir})
		require.Error(t, err)
		require.Empty(t, output)
	})

	t.Run("file can not be read", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can read files regardless of their permissions")
		}

		dir := newTempDir(t)
		a := writeFile(t, dir, "a.txt", "a\n")
		require.NoError(t, os.Chmod(a, 0o000))
		t.Cleanup(func() { _ = os.Chmod(a, 0o644) })

		output, err := aiutils.ConcatFilesToKnowledgeFile(testCtx(), []string{a})
		require.Error(t, err)
		require.Empty(t, output)
	})
}
