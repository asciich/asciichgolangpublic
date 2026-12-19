package aiutils_test

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/aiutils"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
)

const extractTestDate = "2026-12-18T11:49:00+01:00"

// Builds a block in the knowledge file format. body must contain the trailing newline.
func extractTestBlock(path string, body string) string {
	return "----------\n" +
		"path: " + path + "\n" +
		"date: " + extractTestDate + "\n" +
		"----- " + path + " start -----\n" +
		body +
		"----- " + path + " end -----\n"
}

func extractTestReadFile(t *testing.T, path string) string {
	t.Helper()

	content, err := os.ReadFile(path)
	require.NoError(t, err)

	return string(content)
}

func TestExtractKnowledgeFileToFiles(t *testing.T) {
	ctx := context.Background()

	t.Run("writes all files and creates parent directories", func(t *testing.T) {
		root := t.TempDir()
		pathA := filepath.Join(root, "docs", "a.txt")
		pathB := filepath.Join(root, "docs", "sub", "b.txt")

		knowledge := extractTestBlock(pathA, "hello world\n") + extractTestBlock(pathB, "this is the content of b.txt\n")

		written, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.NoError(t, err)
		require.Equal(t, []string{pathA, pathB}, written)

		require.Equal(t, "hello world\n", extractTestReadFile(t, pathA))
		require.Equal(t, "this is the content of b.txt\n", extractTestReadFile(t, pathB))
	})

	t.Run("overwrites an existing file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.txt")
		require.NoError(t, os.WriteFile(path, []byte("old content which is longer\n"), 0o644))

		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, extractTestBlock(path, "new\n"))
		require.NoError(t, err)

		require.Equal(t, "new\n", extractTestReadFile(t, path))
	})

	t.Run("is idempotent", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.txt")
		knowledge := extractTestBlock(path, "hello\n")

		for range 2 {
			written, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
			require.NoError(t, err)
			require.Equal(t, []string{path}, written)
			require.Equal(t, "hello\n", extractTestReadFile(t, path))
		}
	})

	t.Run("empty body creates an empty file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "empty.txt")

		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, extractTestBlock(path, ""))
		require.NoError(t, err)

		require.Equal(t, "", extractTestReadFile(t, path))
	})

	t.Run("content looking like a block is preserved", func(t *testing.T) {
		root := t.TempDir()
		path := filepath.Join(root, "a.txt")
		body := "----------\npath: other.txt\ndate: x\n----- other.txt start -----\n\n\n"

		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, extractTestBlock(path, body))
		require.NoError(t, err)

		require.Equal(t, body, extractTestReadFile(t, path))
	})

	t.Run("value of the date is ignored", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.txt")
		knowledge := strings.Replace(extractTestBlock(path, "hello\n"), extractTestDate, "not a date", 1)

		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.NoError(t, err)

		require.Equal(t, "hello\n", extractTestReadFile(t, path))
	})

	t.Run("whitespace outside of blocks is ignored", func(t *testing.T) {
		root := t.TempDir()
		pathA := filepath.Join(root, "a.txt")
		pathB := filepath.Join(root, "b.txt")

		knowledge := "\n  \n" + extractTestBlock(pathA, "a\n") + "\n\t\n" + extractTestBlock(pathB, "b\n") + "\n\n"

		written, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.NoError(t, err)
		require.Equal(t, []string{pathA, pathB}, written)
	})
}

func TestExtractKnowledgeFileToFiles_RoundTrip(t *testing.T) {
	ctx := context.Background()

	t.Run("restores files written by ConcatFilesToKnowledgeFile", func(t *testing.T) {
		root := t.TempDir()
		files := map[string]string{
			filepath.Join(root, "a.txt"):        "hello world\n",
			filepath.Join(root, "sub", "b.txt"): "line 1\n\nline 3\n\n\n",
		}

		require.NoError(t, nativefiles.CreateDirectory(ctx, filepath.Join(root, "sub"), &filesoptions.CreateOptions{}))
		for path, content := range files {
			require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
		}

		knowledge, err := aiutils.ConcatFilesToKnowledgeFile(ctx, []string{root})
		require.NoError(t, err)

		for path := range files {
			require.NoError(t, os.Remove(path))
		}

		written, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.NoError(t, err)
		require.ElementsMatch(t, []string{filepath.Join(root, "a.txt"), filepath.Join(root, "sub", "b.txt")}, written)

		for path, content := range files {
			require.Equal(t, content, extractTestReadFile(t, path))
		}
	})

	t.Run("a file without trailing newline gets one", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.txt")
		require.NoError(t, os.WriteFile(path, []byte("no newline"), 0o644))

		knowledge, err := aiutils.ConcatFilesToKnowledgeFile(ctx, []string{path})
		require.NoError(t, err)

		_, err = aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.NoError(t, err)

		require.Equal(t, "no newline\n", extractTestReadFile(t, path))
	})
}

func TestExtractKnowledgeFileToFiles_Errors(t *testing.T) {
	ctx := context.Background()

	t.Run("empty knowledge", func(t *testing.T) {
		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, "")
		require.Error(t, err)
	})

	t.Run("whitespace only knowledge", func(t *testing.T) {
		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, "  \n\n")
		require.Error(t, err)
	})

	malformed := map[string]string{
		"missing path line":    "----------\ndate: " + extractTestDate + "\n----- a.txt start -----\nx\n----- a.txt end -----\n",
		"missing date line":    "----------\npath: a.txt\n----- a.txt start -----\nx\n----- a.txt end -----\n",
		"wrong order":          "----------\ndate: " + extractTestDate + "\npath: a.txt\n----- a.txt start -----\nx\n----- a.txt end -----\n",
		"missing start":        "----------\npath: a.txt\ndate: " + extractTestDate + "\nx\n----- a.txt end -----\n",
		"start path differs":   "----------\npath: a.txt\ndate: " + extractTestDate + "\n----- b.txt start -----\nx\n----- a.txt end -----\n",
		"missing end":          "----------\npath: a.txt\ndate: " + extractTestDate + "\n----- a.txt start -----\nx\n",
		"end path differs":     "----------\npath: a.txt\ndate: " + extractTestDate + "\n----- a.txt start -----\nx\n----- b.txt end -----\n",
		"empty path":           "----------\npath: \ndate: " + extractTestDate + "\n----- " + " start -----\nx\n----- " + " end -----\n",
		"truncated after path": "----------\npath: a.txt\n",
	}
	for name, knowledge := range malformed {
		t.Run("malformed block: "+name, func(t *testing.T) {
			_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
			require.Error(t, err)
		})
	}

	t.Run("text which is not whitespace outside of a block", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.txt")
		block := extractTestBlock(path, "x\n")

		for name, knowledge := range map[string]string{
			"before":  "Here are your files:\n" + block,
			"between": block + "some text\n" + extractTestBlock(path+"2", "y\n"),
			"after":   block + "Hope this helps.\n",
		} {
			t.Run(name, func(t *testing.T) {
				_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
				require.Error(t, err)
			})
		}
	})

	t.Run("same path in more than one block", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.txt")

		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, extractTestBlock(path, "1\n")+extractTestBlock(path, "2\n"))
		require.Error(t, err)
		require.NoFileExists(t, path)
	})

	t.Run("path is a directory", func(t *testing.T) {
		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, extractTestBlock(t.TempDir(), "x\n"))
		require.Error(t, err)
	})

	t.Run("nothing is written if a later block is invalid", func(t *testing.T) {
		root := t.TempDir()
		pathA := filepath.Join(root, "a.txt")

		knowledge := extractTestBlock(pathA, "x\n") + extractTestBlock(root, "directory\n")

		written, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.Error(t, err)
		require.Empty(t, written)
		require.NoFileExists(t, pathA)
	})

	t.Run("nothing is written if a later block is malformed", func(t *testing.T) {
		pathA := filepath.Join(t.TempDir(), "a.txt")

		knowledge := extractTestBlock(pathA, "x\n") + "----------\npath: b.txt\n"

		_, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.Error(t, err)
		require.NoFileExists(t, pathA)
	})

	t.Run("cancelled context", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "a.txt")

		cancelledCtx, cancel := context.WithCancel(ctx)
		cancel()

		written, err := aiutils.ExtractKnowledgeFileToFiles(cancelledCtx, extractTestBlock(path, "x\n"))
		require.ErrorIs(t, err, context.Canceled)
		require.Empty(t, written)
		require.NoFileExists(t, path)
	})
}

func TestExtractKnowledgeFileToFiles_RoundTripMultipleFiles(t *testing.T) {
	ctx := context.Background()

	// Creates the source tree and returns the files (path -> content) and the sourcePaths for Concat.
	setup := func(t *testing.T) (string, map[string]string, []string) {
		src := filepath.Join(t.TempDir(), "src")
		dir := filepath.Join(src, "dir")

		files := map[string]string{
			filepath.Join(src, "z.txt"):                "z is first in sourcePaths\n",
			filepath.Join(src, "a.txt"):                "hello world\n",
			filepath.Join(dir, "b.txt"):                "line 1\n\nline 3\n\n\n",
			filepath.Join(dir, "nested", "c.txt"):      "nested\n",
			filepath.Join(dir, "umlaut.txt"):           "äöü 日本語 🙂\n",
			filepath.Join(dir, "looks-like-block.txt"): "----------\npath: x\ndate: y\n",
		}

		for path, content := range files {
			require.NoError(t, nativefiles.CreateDirectory(ctx, filepath.Dir(path), &filesoptions.CreateOptions{}))
			require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
		}

		// Mix of file, directory and file, deliberately not in alphabetical order.
		sourcePaths := []string{filepath.Join(src, "z.txt"), dir, filepath.Join(src, "a.txt")}

		return src, files, sourcePaths
	}

	t.Run("files are restored after the whole source tree was removed", func(t *testing.T) {
		src, files, sourcePaths := setup(t)

		knowledge, err := aiutils.ConcatFilesToKnowledgeFile(ctx, sourcePaths)
		require.NoError(t, err)

		// Removes files and directories, so the parent directories have to be created again.
		require.NoError(t, os.RemoveAll(src))

		written, err := aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.NoError(t, err)

		// Same order as Concat: sourcePaths order, files of a directory sorted alphabetically.
		dir := filepath.Join(src, "dir")
		require.Equal(t, []string{
			filepath.Join(src, "z.txt"),
			filepath.Join(dir, "b.txt"),
			filepath.Join(dir, "looks-like-block.txt"),
			filepath.Join(dir, "nested", "c.txt"),
			filepath.Join(dir, "umlaut.txt"),
			filepath.Join(src, "a.txt"),
		}, written)
		require.True(t, sort.StringsAreSorted(written[1:5]))

		for path, content := range files {
			require.Equal(t, content, extractTestReadFile(t, path), path)
		}
	})

	t.Run("changed files are overwritten with the original content", func(t *testing.T) {
		_, files, sourcePaths := setup(t)

		knowledge, err := aiutils.ConcatFilesToKnowledgeFile(ctx, sourcePaths)
		require.NoError(t, err)

		for path := range files {
			require.NoError(t, os.WriteFile(path, []byte("changed after concat, and much longer than the original content"), 0o644))
		}

		_, err = aiutils.ExtractKnowledgeFileToFiles(ctx, knowledge)
		require.NoError(t, err)

		for path, content := range files {
			require.Equal(t, content, extractTestReadFile(t, path), path)
		}
	})

	t.Run("concat of the extracted files equals the original knowledge except the date", func(t *testing.T) {
		src, _, sourcePaths := setup(t)

		first, err := aiutils.ConcatFilesToKnowledgeFile(ctx, sourcePaths)
		require.NoError(t, err)

		require.NoError(t, os.RemoveAll(src))
		_, err = aiutils.ExtractKnowledgeFileToFiles(ctx, first)
		require.NoError(t, err)

		second, err := aiutils.ConcatFilesToKnowledgeFile(ctx, sourcePaths)
		require.NoError(t, err)

		stripDates := func(s string) string {
			lines := []string{}
			for _, line := range strings.Split(s, "\n") {
				if !strings.HasPrefix(line, "date: ") {
					lines = append(lines, line)
				}
			}
			return strings.Join(lines, "\n")
		}

		require.Equal(t, stripDates(first), stripDates(second))
	})
}
