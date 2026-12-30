package gitutils_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorexecoo"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefiles"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/tempfiles"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/commandexecutorgit"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/nativegit"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
)

type cloneImplementation struct {
	Name  string
	Clone func(ctx context.Context, options *gitparameteroptions.CloneOptions) (gitinterfaces.GitRepository, error)
}

func getCloneImplementations() []cloneImplementation {
	return []cloneImplementation{
		{
			Name:  "gitutils",
			Clone: gitutils.Clone,
		},
		{
			Name:  "nativegit",
			Clone: nativegit.Clone,
		},
		{
			Name: "commandexecutorgit_exec",
			Clone: func(ctx context.Context, options *gitparameteroptions.CloneOptions) (gitinterfaces.GitRepository, error) {
				return commandexecutorgit.Clone(ctx, commandexecutorexecoo.Exec(), options)
			},
		},
		{
			Name: "commandexecutorgit_bash",
			Clone: func(ctx context.Context, options *gitparameteroptions.CloneOptions) (gitinterfaces.GitRepository, error) {
				return commandexecutorgit.Clone(ctx, commandexecutorbashoo.Bash(), options)
			},
		},
	}
}

// Creates a local repository with an initial commit which is used as source for the clone.
// The caller is responsible to delete the returned repository.
func createCloneOriginWithCommit(ctx context.Context, t *testing.T) gitinterfaces.GitRepository {
	originDir, err := tempfiles.CreateTempDir(ctx)
	require.NoError(t, err)

	originRepo := getGitRepoByImplementationNameAndPath(t, "nativegitoo", originDir)

	err = originRepo.Init(ctx, &parameteroptions.CreateRepositoryOptions{
		InitializeWithDefaultAuthor: true,
		InitializeWithEmptyCommit:   true,
	})
	require.NoError(t, err)

	return originRepo
}

func Test_Clone(t *testing.T) {
	implementations := getCloneImplementations()

	for _, impl := range implementations {
		t.Run(impl.Name+"_clone into not yet existing output dir", func(t *testing.T) {
			ctx := getCtx()

			originRepo := createCloneOriginWithCommit(ctx, t)
			defer originRepo.Delete(ctx, &filesoptions.DeleteOptions{})

			originPath, err := originRepo.GetPath()
			require.NoError(t, err)

			tempDir, err := tempfiles.CreateTempDir(ctx)
			require.NoError(t, err)
			defer nativefiles.Delete(ctx, tempDir, &filesoptions.DeleteOptions{})

			outputDir := filepath.Join(tempDir, "clone")

			cloned, err := impl.Clone(ctx, &gitparameteroptions.CloneOptions{
				Url:       originPath,
				OutputDir: outputDir,
			})
			require.NoError(t, err)
			require.NotNil(t, cloned)

			clonedPath, err := cloned.GetPath()
			require.NoError(t, err)
			require.EqualValues(t, outputDir, clonedPath)

			isGitRepo, err := cloned.IsGitRepository(ctx)
			require.NoError(t, err)
			require.True(t, isGitRepo)

			originHash, err := originRepo.GetCurrentCommitHash(ctx)
			require.NoError(t, err)

			clonedHash, err := cloned.GetCurrentCommitHash(ctx)
			require.NoError(t, err)

			require.EqualValues(t, originHash, clonedHash)
		})

		t.Run(impl.Name+"_clone into existing empty output dir", func(t *testing.T) {
			ctx := getCtx()

			originRepo := createCloneOriginWithCommit(ctx, t)
			defer originRepo.Delete(ctx, &filesoptions.DeleteOptions{})

			originPath, err := originRepo.GetPath()
			require.NoError(t, err)

			outputDir, err := tempfiles.CreateTempDir(ctx)
			require.NoError(t, err)
			defer nativefiles.Delete(ctx, outputDir, &filesoptions.DeleteOptions{})

			cloned, err := impl.Clone(ctx, &gitparameteroptions.CloneOptions{
				Url:       originPath,
				OutputDir: outputDir,
			})
			require.NoError(t, err)

			isGitRepo, err := cloned.IsGitRepository(ctx)
			require.NoError(t, err)
			require.True(t, isGitRepo)
		})

		t.Run(impl.Name+"_clone is idempotent", func(t *testing.T) {
			ctx := getCtx()

			originRepo := createCloneOriginWithCommit(ctx, t)
			defer originRepo.Delete(ctx, &filesoptions.DeleteOptions{})

			originPath, err := originRepo.GetPath()
			require.NoError(t, err)

			tempDir, err := tempfiles.CreateTempDir(ctx)
			require.NoError(t, err)
			defer nativefiles.Delete(ctx, tempDir, &filesoptions.DeleteOptions{})

			options := &gitparameteroptions.CloneOptions{
				Url:       originPath,
				OutputDir: filepath.Join(tempDir, "clone"),
			}

			for range 2 {
				cloned, err := impl.Clone(ctx, options)
				require.NoError(t, err)

				isGitRepo, err := cloned.IsGitRepository(ctx)
				require.NoError(t, err)
				require.True(t, isGitRepo)
			}
		})

		t.Run(impl.Name+"_clone empty repository", func(t *testing.T) {
			ctx := getCtx()

			originDir, err := tempfiles.CreateTempDir(ctx)
			require.NoError(t, err)
			defer nativefiles.Delete(ctx, originDir, &filesoptions.DeleteOptions{})

			_, err = nativegit.InitializeEmptyGitRepository(ctx, originDir)
			require.NoError(t, err)

			tempDir, err := tempfiles.CreateTempDir(ctx)
			require.NoError(t, err)
			defer nativefiles.Delete(ctx, tempDir, &filesoptions.DeleteOptions{})

			cloned, err := impl.Clone(ctx, &gitparameteroptions.CloneOptions{
				Url:       originDir,
				OutputDir: filepath.Join(tempDir, "clone"),
			})
			require.NoError(t, err)

			isGitRepo, err := cloned.IsGitRepository(ctx)
			require.NoError(t, err)
			require.True(t, isGitRepo)
		})

		t.Run(impl.Name+"_nil options returns error", func(t *testing.T) {
			ctx := getCtx()

			cloned, err := impl.Clone(ctx, nil)
			require.Error(t, err)
			require.Nil(t, cloned)
		})

		t.Run(impl.Name+"_empty url returns error", func(t *testing.T) {
			ctx := getCtx()

			tempDir, err := tempfiles.CreateTempDir(ctx)
			require.NoError(t, err)
			defer nativefiles.Delete(ctx, tempDir, &filesoptions.DeleteOptions{})

			cloned, err := impl.Clone(ctx, &gitparameteroptions.CloneOptions{
				OutputDir: filepath.Join(tempDir, "clone"),
			})
			require.Error(t, err)
			require.Nil(t, cloned)
		})

		t.Run(impl.Name+"_empty output dir returns error", func(t *testing.T) {
			ctx := getCtx()

			cloned, err := impl.Clone(ctx, &gitparameteroptions.CloneOptions{
				Url: "https://example.com/repo.git",
			})
			require.Error(t, err)
			require.Nil(t, cloned)
		})
	}
}
