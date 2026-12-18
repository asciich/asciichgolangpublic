package nativefiles_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

// Text which is only part of the error message if files were found but all of them were filtered out.
//
// Do not use a generic word like "filter" for assertions:
// The error contains the stack trace and therefore the name of this test file
// ("listfiles_filter_test.go") and test functions ("TestListFiles_Filters").
const errTextAllFilesFilteredOut = "left after filtering"

// Reproduces the CLI case: ListFiles with MatchBasenamePattern ["^info.json$"]
// on a directory which contains files but no info.json.
func TestListFiles_Filters(t *testing.T) {
	t.Run("match basename pattern finds nested files", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir,
			"a.txt",
			"one/info.json",
			"one/content.md",
			"two/deeper/info.json",
			"two/other.json",
		)

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "one/info.json"),
			filepath.Join(dir, "two/deeper/info.json"),
		}, fileList)
	})

	t.Run("match pattern without match returns error mentioning the filter", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "cmd/app/main.go", "cmd/app/cmd/root.go")

		fileList, err := nativefiles.ListFiles(getCtx(), filepath.Join(dir, "cmd"), &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
		})
		require.Error(t, err)
		require.Nil(t, fileList)
		require.ErrorContains(t, err, errTextAllFilesFilteredOut)
		require.ErrorContains(t, err, "2 file(s) found")
		require.ErrorContains(t, err, "^info.json$")
	})

	t.Run("empty directory error does not mention the filter", func(t *testing.T) {
		dir := newTempDir(t)

		_, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
		})
		require.Error(t, err)
		require.ErrorContains(t, err, "No files in")
		require.NotContains(t, err.Error(), errTextAllFilesFilteredOut)
	})

	t.Run("match pattern without match allow empty", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/b.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern:          []string{"^info.json$"},
			AllowEmptyListIfNoFileIsFound: true,
		})
		require.NoError(t, err)
		require.Empty(t, fileList)
	})

	t.Run("multiple match patterns", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "b.md", "c.go", "sub/d.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{`\.txt$`, `\.md$`},
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "b.md"),
			filepath.Join(dir, "sub/d.txt"),
		}, fileList)
	})

	t.Run("exclude basename pattern", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "b.md", "sub/c.md")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			ExcludeBasenamePattern: []string{`\.md$`},
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join(dir, "a.txt")}, fileList)
	})

	t.Run("exclude whole path pattern", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "vendor/b.txt", "sub/c.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			ExcludePatternWholepath: []string{"/vendor/"},
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "sub/c.txt"),
		}, fileList)
	})

	t.Run("everything excluded returns error mentioning the filter", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.md", "b.md")

		_, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			ExcludeBasenamePattern: []string{`\.md$`},
		})
		require.Error(t, err)
		require.ErrorContains(t, err, errTextAllFilesFilteredOut)
		require.ErrorContains(t, err, "2 file(s) found")
	})

	t.Run("match and exclude combined", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.json", "b.json", "c.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern:   []string{`\.json$`},
			ExcludeBasenamePattern: []string{`^b`},
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join(dir, "a.json")}, fileList)
	})

	t.Run("match pattern non recursive", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "info.json", "sub/info.json")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
			NonRecursive:         true,
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join(dir, "info.json")}, fileList)
	})

	t.Run("match pattern with relative path", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "knowledge/one/info.json", "knowledge/one/content.md", "cmd/main.go")
		t.Chdir(dir)

		fileList, err := nativefiles.ListFiles(getCtx(), "knowledge", &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join("knowledge", "one", "info.json")}, fileList)

		// the CLI case: relative dir without any info.json
		_, err = nativefiles.ListFiles(getCtx(), "cmd", &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
		})
		require.Error(t, err)
		require.ErrorContains(t, err, errTextAllFilesFilteredOut)
	})

	t.Run("filters are applied to files inside a symlinked directory", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt")
		createTestFiles(t, dir2, "target/info.json", "target/other.txt")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "symlink")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join(dir, "symlink/info.json")}, fileList)
	})

	t.Run("match pattern with ReturnRelativePaths", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "one/info.json")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			MatchBasenamePattern: []string{"^info.json$"},
			ReturnRelativePaths:  true,
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{"one/info.json"}, fileList)
	})
}

func TestListFiles_SymlinkLoops(t *testing.T) {
	t.Run("symlink to parent directory does not recurse forever", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/b.txt")
		require.NoError(t, os.Symlink(dir, filepath.Join(dir, "sub", "loop")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "sub/b.txt"),
		}, fileList)
	})

	t.Run("symlink to itself directory", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt")
		require.NoError(t, os.Symlink(dir, filepath.Join(dir, "self")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join(dir, "a.txt")}, fileList)
	})

	t.Run("mutual symlink loop between two directories", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt")
		createTestFiles(t, dir2, "b.txt")
		require.NoError(t, os.Symlink(dir2, filepath.Join(dir, "to2")))
		require.NoError(t, os.Symlink(dir, filepath.Join(dir2, "to1")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "to2/b.txt"),
		}, fileList)
	})

	t.Run("same directory symlinked twice is listed twice", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir2, "target/e.txt")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "link1")))
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "link2")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "link1/e.txt"),
			filepath.Join(dir, "link2/e.txt"),
		}, fileList)
	})
}
