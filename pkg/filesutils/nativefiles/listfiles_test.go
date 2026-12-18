package nativefiles_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/tempfiles"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

// createTestFiles creates the given files (relative to base) including all parent directories.
// Entries ending with "/" are created as (empty) directories.
func createTestFiles(t *testing.T, base string, relPaths ...string) {
	t.Helper()

	for _, rel := range relPaths {
		full := filepath.Join(base, rel)

		if len(rel) > 0 && rel[len(rel)-1] == '/' {
			require.NoError(t, os.MkdirAll(full, 0o755))
			continue
		}

		require.NoError(t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(t, os.WriteFile(full, []byte("content"), 0o644))
	}
}

func newTempDir(t *testing.T) string {
	t.Helper()

	ctx := getCtx()
	dir, err := tempfiles.CreateTempDir(ctx)
	require.NoError(t, err)
	t.Cleanup(func() { _ = nativefiles.Delete(ctx, dir, &filesoptions.DeleteOptions{}) })

	return dir
}

func TestListFiles(t *testing.T) {
	t.Run("empty dir allow empty list", func(t *testing.T) {
		ctx := getCtx()

		dir, err := tempfiles.CreateTempDir(ctx)
		require.NoError(t, err)
		defer func() { _ = nativefiles.Delete(ctx, dir, &filesoptions.DeleteOptions{}) }()

		fileList, err := nativefiles.ListFiles(ctx, dir, &parameteroptions.ListFileOptions{
			AllowEmptyListIfNoFileIsFound: true,
		})
		require.NoError(t, err)
		require.Empty(t, fileList)
	})

	t.Run("empty dir", func(t *testing.T) {
		ctx := getCtx()

		dir, err := tempfiles.CreateTempDir(ctx)
		require.NoError(t, err)
		defer func() { _ = nativefiles.Delete(ctx, dir, &filesoptions.DeleteOptions{}) }()

		fileList, err := nativefiles.ListFiles(ctx, dir, &parameteroptions.ListFileOptions{
			AllowEmptyListIfNoFileIsFound: false,
		})
		require.Error(t, err)
		require.Nil(t, fileList)
	})

	t.Run("empty path", func(t *testing.T) {
		fileList, err := nativefiles.ListFiles(getCtx(), "", &parameteroptions.ListFileOptions{})
		require.Error(t, err)
		require.Nil(t, fileList)
	})

	t.Run("nil options", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, nil)
		require.Error(t, err)
		require.Nil(t, fileList)
	})

	t.Run("non existing directory", func(t *testing.T) {
		dir := newTempDir(t)

		fileList, err := nativefiles.ListFiles(getCtx(), filepath.Join(dir, "does-not-exist"), &parameteroptions.ListFileOptions{})
		require.Error(t, err)
		require.Nil(t, fileList)
	})

	t.Run("non existing directory non recursive", func(t *testing.T) {
		dir := newTempDir(t)

		fileList, err := nativefiles.ListFiles(getCtx(), filepath.Join(dir, "does-not-exist"), &parameteroptions.ListFileOptions{NonRecursive: true})
		require.Error(t, err)
		require.Nil(t, fileList)
	})

	t.Run("does not modify the options passed by the caller", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/")

		options := &parameteroptions.ListFileOptions{}
		_, err := nativefiles.ListFiles(getCtx(), dir, options)
		require.NoError(t, err)
		require.False(t, options.OnlyFiles, "ListFiles must work on a copy of the options")
	})

	t.Run("nested directories recursive", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir,
			"a.txt",
			"sub1/b.txt",
			"sub1/sub2/c.txt",
			"sub1/sub2/sub3/d.txt",
			"other/e.txt",
		)

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "other/e.txt"),
			filepath.Join(dir, "sub1/b.txt"),
			filepath.Join(dir, "sub1/sub2/c.txt"),
			filepath.Join(dir, "sub1/sub2/sub3/d.txt"),
		}, fileList)
	})

	t.Run("directories are not returned", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "emptysubdir/", "sub/b.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "sub/b.txt"),
		}, fileList)
	})

	t.Run("directory containing only subdirectories recursive", func(t *testing.T) {
		// Same layout as 'cmd/' in the repository: no files directly in the dir.
		dir := newTempDir(t)
		createTestFiles(t, dir,
			"cmd/asciichgolangpublic/main.go",
			"cmd/asciichgolangpublic/cmd/root.go",
		)

		fileList, err := nativefiles.ListFiles(getCtx(), filepath.Join(dir, "cmd"), &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "cmd/asciichgolangpublic/cmd/root.go"),
			filepath.Join(dir, "cmd/asciichgolangpublic/main.go"),
		}, fileList)
	})

	t.Run("results are sorted", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "z.txt", "m/b.txt", "a.txt", "m/a.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "m/a.txt"),
			filepath.Join(dir, "m/b.txt"),
			filepath.Join(dir, "z.txt"),
		}, fileList)
	})
}

// Reproduces the CLI call: `... concat-files-to-knowledge-file cmd`
// where 'cmd' is a RELATIVE path.
func TestListFiles_RelativePath(t *testing.T) {
	for _, path := range []string{"cmd", "cmd/", "./cmd", "./cmd/"} {
		t.Run("directory with only subdirectories, path="+path, func(t *testing.T) {
			dir := newTempDir(t)
			createTestFiles(t, dir,
				"cmd/asciichgolangpublic/main.go",
				"cmd/asciichgolangpublic/cmd/root.go",
				"README.md",
			)
			t.Chdir(dir) // not compatible with t.Parallel()

			fileList, err := nativefiles.ListFiles(getCtx(), path, &parameteroptions.ListFileOptions{})
			require.NoError(t, err)
			require.Len(t, fileList, 2)
			for _, f := range fileList {
				require.Contains(t, f, "cmd")
				// Every returned path must be usable from the current working directory.
				require.FileExists(t, f)
			}
			require.Contains(t, fileList, filepath.Join("cmd", "asciichgolangpublic", "main.go"))
			require.Contains(t, fileList, filepath.Join("cmd", "asciichgolangpublic", "cmd", "root.go"))
		})
	}

	t.Run("relative path with files directly inside", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "pkg/a.txt", "pkg/b.txt")
		t.Chdir(dir)

		fileList, err := nativefiles.ListFiles(getCtx(), "pkg", &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join("pkg", "a.txt"),
			filepath.Join("pkg", "b.txt"),
		}, fileList)
	})

	t.Run("relative path non recursive", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "pkg/a.txt", "pkg/sub/b.txt")
		t.Chdir(dir)

		fileList, err := nativefiles.ListFiles(getCtx(), "pkg", &parameteroptions.ListFileOptions{NonRecursive: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join("pkg", "a.txt")}, fileList)
	})

	t.Run("relative path with ReturnRelativePaths", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "pkg/a.txt", "pkg/sub/b.txt")
		t.Chdir(dir)

		fileList, err := nativefiles.ListFiles(getCtx(), "pkg", &parameteroptions.ListFileOptions{ReturnRelativePaths: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{"a.txt", "sub/b.txt"}, fileList)
	})

	t.Run("dot as path", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/b.txt")
		t.Chdir(dir)

		fileList, err := nativefiles.ListFiles(getCtx(), ".", &parameteroptions.ListFileOptions{ReturnRelativePaths: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{"a.txt", "sub/b.txt"}, fileList)
	})
}

func TestListFiles_NonRecursive(t *testing.T) {
	t.Run("only files directly in the directory", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "b.txt", "sub/c.txt", "sub/sub2/d.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{NonRecursive: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "b.txt"),
		}, fileList)
	})

	t.Run("directory with only subdirectories", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "sub/c.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{NonRecursive: true})
		require.Error(t, err)
		require.Nil(t, fileList)
	})

	t.Run("directory with only subdirectories allow empty", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "sub/c.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			NonRecursive:                  true,
			AllowEmptyListIfNoFileIsFound: true,
		})
		require.NoError(t, err)
		require.Empty(t, fileList)
	})

	t.Run("empty dir", func(t *testing.T) {
		dir := newTempDir(t)

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{NonRecursive: true})
		require.Error(t, err)
		require.Nil(t, fileList)
	})

	t.Run("symlink to file", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt")
		createTestFiles(t, dir2, "target")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "link.txt")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{NonRecursive: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "link.txt"),
		}, fileList)
	})

	t.Run("symlink to directory", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/ignored.txt")
		createTestFiles(t, dir2, "target/e.txt", "target/f.txt")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "symlink")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{NonRecursive: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "symlink/e.txt"),
			filepath.Join(dir, "symlink/f.txt"),
		}, fileList)
	})
}

func TestListFiles_ReturnRelativePaths(t *testing.T) {
	t.Run("recursive", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/b.txt", "sub/sub2/c.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{ReturnRelativePaths: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{"a.txt", "sub/b.txt", "sub/sub2/c.txt"}, fileList)
	})

	t.Run("non recursive", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/b.txt")

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			ReturnRelativePaths: true,
			NonRecursive:        true,
		})
		require.NoError(t, err)
		require.EqualValues(t, []string{"a.txt"}, fileList)
	})

	t.Run("with symlink to directory", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt")
		createTestFiles(t, dir2, "target/e.txt")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "symlink")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{ReturnRelativePaths: true})
		require.NoError(t, err)
		require.EqualValues(t, []string{"a.txt", "symlink/e.txt"}, fileList)
	})

	t.Run("empty dir allow empty", func(t *testing.T) {
		dir := newTempDir(t)

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{
			ReturnRelativePaths:           true,
			AllowEmptyListIfNoFileIsFound: true,
		})
		require.NoError(t, err)
		require.Empty(t, fileList)
	})
}

func Test_ListFilesWithSymlinks(t *testing.T) {
	t.Run("without symlink", func(t *testing.T) {
		ctx := getCtx()

		dir, err := tempfiles.CreateTempDir(ctx)
		require.NoError(t, err)
		defer func() { _ = nativefiles.Delete(ctx, dir, &filesoptions.DeleteOptions{}) }()

		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "a.txt"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "b.txt"), &filesoptions.CreateOptions{}))

		fileList, err := nativefiles.ListFiles(ctx, dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		expected := []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "b.txt"),
		}
		require.EqualValues(t, expected, fileList)
	})

	t.Run("symlink to file", func(t *testing.T) {
		ctx := getCtx()

		dir, err := tempfiles.CreateTempDir(ctx)
		require.NoError(t, err)
		defer func() { _ = nativefiles.Delete(ctx, dir, &filesoptions.DeleteOptions{}) }()

		dir2, err := tempfiles.CreateTempDir(ctx)
		require.NoError(t, err)
		defer func() { _ = nativefiles.Delete(ctx, dir2, &filesoptions.DeleteOptions{}) }()

		// regular files
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "a.txt"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "b.txt"), &filesoptions.CreateOptions{}))

		// symlink
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir2, "target"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.CreateSymlink(ctx, filepath.Join(dir2, "target"), filepath.Join(dir, "c.txt")))

		fileList, err := nativefiles.ListFiles(ctx, dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		expected := []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "b.txt"),
			filepath.Join(dir, "c.txt"),
		}
		require.EqualValues(t, expected, fileList)
	})

	t.Run("symlink to directory", func(t *testing.T) {
		ctx := getCtx()

		dir, err := tempfiles.CreateTempDir(ctx)
		require.NoError(t, err)
		defer func() { _ = nativefiles.Delete(ctx, dir, &filesoptions.DeleteOptions{}) }()

		dir2, err := tempfiles.CreateTempDir(ctx)
		require.NoError(t, err)
		defer func() { _ = nativefiles.Delete(ctx, dir2, &filesoptions.DeleteOptions{}) }()

		// regular files
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "a.txt"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "b.txt"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.CreateDirectory(ctx, filepath.Join(dir, "directory"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "directory", "c.txt"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir, "directory", "d.txt"), &filesoptions.CreateOptions{}))

		// symlink
		require.NoError(t, nativefiles.CreateDirectory(ctx, filepath.Join(dir2, "target"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir2, "target", "e.txt"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.Create(ctx, filepath.Join(dir2, "target", "f.txt"), &filesoptions.CreateOptions{}))
		require.NoError(t, nativefiles.CreateSymlink(ctx, filepath.Join(dir2, "target"), filepath.Join(dir, "symlink")))

		fileList, err := nativefiles.ListFiles(ctx, dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		expected := []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "b.txt"),
			filepath.Join(dir, "directory/c.txt"),
			filepath.Join(dir, "directory/d.txt"),
			filepath.Join(dir, "symlink/e.txt"),
			filepath.Join(dir, "symlink/f.txt"),
		}
		require.EqualValues(t, expected, fileList)
	})

	t.Run("symlink to directory in a subdirectory", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt", "sub/b.txt")
		createTestFiles(t, dir2, "target/e.txt")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "sub", "symlink")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "sub/b.txt"),
			filepath.Join(dir, "sub/symlink/e.txt"),
		}, fileList)
	})

	t.Run("symlink to directory containing nested directories", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt")
		createTestFiles(t, dir2, "target/e.txt", "target/nested/f.txt", "target/nested/deeper/g.txt")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "symlink")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "symlink/e.txt"),
			filepath.Join(dir, "symlink/nested/deeper/g.txt"),
			filepath.Join(dir, "symlink/nested/f.txt"),
		}, fileList)
	})

	t.Run("symlink to empty directory must not fail the whole listing", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir, "a.txt")
		createTestFiles(t, dir2, "emptytarget/")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "emptytarget"), filepath.Join(dir, "symlink")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join(dir, "a.txt")}, fileList)
	})

	t.Run("directory with only a symlink to a directory", func(t *testing.T) {
		dir := newTempDir(t)
		dir2 := newTempDir(t)
		createTestFiles(t, dir2, "target/e.txt")
		require.NoError(t, os.Symlink(filepath.Join(dir2, "target"), filepath.Join(dir, "symlink")))

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{filepath.Join(dir, "symlink/e.txt")}, fileList)
	})

	t.Run("relative symlink target", func(t *testing.T) {
		dir := newTempDir(t)
		createTestFiles(t, dir, "real/e.txt", "a.txt")
		require.NoError(t, os.Symlink("real", filepath.Join(dir, "link"))) // relative target

		fileList, err := nativefiles.ListFiles(getCtx(), dir, &parameteroptions.ListFileOptions{})
		require.NoError(t, err)
		require.EqualValues(t, []string{
			filepath.Join(dir, "a.txt"),
			filepath.Join(dir, "link/e.txt"),
			filepath.Join(dir, "real/e.txt"),
		}, fileList)
	})
}
