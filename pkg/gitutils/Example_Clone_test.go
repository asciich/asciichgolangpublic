package gitutils_test

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/tempfiles"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/mustutils"
)

// This example clones a github repository by its URL into a temporary directory.
//
// There is no "// Output:" comment since the example needs network access.
// It is therefore only compiled but not executed during the tests.
func ExampleClone() {
	ctx := context.Background()

	// The directory used to hold the cloned repository:
	tempDir := mustutils.Must(tempfiles.CreateTempDir(ctx))
	defer nativefiles.Delete(ctx, tempDir, &filesoptions.DeleteOptions{})

	// Clone the repository by its URL.
	// The output directory is created if it does not exist yet.
	repo, err := gitutils.Clone(
		ctx,
		&gitparameteroptions.CloneOptions{
			Url:       "https://github.com/asciich/asciichgolangpublic.git",
			OutputDir: filepath.Join(tempDir, "asciichgolangpublic"),
		},
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	// The returned repository can be used like any other git repository:
	path := mustutils.Must(repo.GetPath())
	fmt.Println("Repository cloned to:", path)
}
