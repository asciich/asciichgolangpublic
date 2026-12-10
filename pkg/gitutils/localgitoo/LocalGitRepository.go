package localgitoo

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorbashoo"
	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandoutput"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/datatypes/stringsutils"
	"github.com/asciich/asciichgolangpublic/pkg/files"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/filesoptions"
	"github.com/asciich/asciichgolangpublic/pkg/filesutils/nativefilesoo"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitlabutils/gitlabciyaml"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitlabutils/gitlabservice"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/gitparameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/gitutils/nativegitoo"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/parameteroptions"
	"github.com/asciich/asciichgolangpublic/pkg/shellutils/shelllinehandler"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

type LocalGitRepository struct {
	files.LocalDirectory
	gitgeneric.GitRepositoryBase
}

func GetLocalGitRepositoryFromDirectory(directory filesinterfaces.Directory) (repo gitinterfaces.GitRepository, err error) {
	if directory == nil {
		return nil, tracederrors.TracedErrorNil("directory")
	}

	isLocalDirectory, err := directory.IsLocalDirectory()
	if err != nil {
		return nil, err
	}

	if !isLocalDirectory {
		return nil, tracederrors.TracedError("Only local directories are supported.")
	}

	localPath, err := directory.GetLocalPath()
	if err != nil {
		return nil, err
	}

	repo, err = GetLocalGitRepositoryByPath(localPath)
	if err != nil {
		return nil, err
	}

	return repo, nil
}

func GetLocalGitRepositoryFromLocalDirectory(localDirectory *files.LocalDirectory) (l *LocalGitRepository, err error) {
	if localDirectory == nil {
		return nil, tracederrors.TracedErrorNil("directory")
	}

	localPath, err := localDirectory.GetLocalPath()
	if err != nil {
		return nil, err
	}

	l, err = GetLocalGitRepositoryByPath(localPath)
	if err != nil {
		return nil, err
	}

	return l, nil
}

func GetLocalGitRepositoryByPath(path string) (l *LocalGitRepository, err error) {
	if path == "" {
		return nil, tracederrors.TracedErrorEmptyString("path")
	}

	l = NewLocalGitRepository()

	err = l.SetLocalPath(path)
	if err != nil {
		return nil, err
	}

	return l, nil
}

func MustGetLocalGitRepositoryFromDirectory(directory filesinterfaces.Directory) (repo gitinterfaces.GitRepository) {
	repo, err := GetLocalGitRepositoryFromDirectory(directory)
	if err != nil {
		logging.LogGoErrorFatal(err)
	}

	return repo
}

func MustGetLocalGitRepositoryByPath(path string) (l *LocalGitRepository) {
	l, err := GetLocalGitRepositoryByPath(path)
	if err != nil {
		logging.LogGoErrorFatal(err)
	}

	return l
}

func NewLocalGitRepository() (l *LocalGitRepository) {
	l = new(LocalGitRepository)

	err := l.SetParentDirectoryForBaseClass(l)
	if err != nil {
		panic(err)
	}

	err = l.SetParentRepositoryForBaseClass(l)
	if err != nil {
		panic(err)
	}

	return l
}

// TODO remove: LocalGitRepository should purely base on goGit, not by calling the git binary.
func (l *LocalGitRepository) RunGitCommand(ctx context.Context, gitCommand []string) (commandOutput *commandoutput.CommandOutput, err error) {
	if gitCommand == nil {
		return nil, tracederrors.TracedErrorEmptyString("gitCommand")
	}

	repoRootPath, err := l.GetRootDirectoryPath(ctx)
	if err != nil {
		return nil, err
	}

	gitCommandString, err := shelllinehandler.Join(gitCommand)
	if err != nil {
		return nil, err
	}

	command := fmt.Sprintf(
		"git -C '%s' %s",
		repoRootPath,
		gitCommandString,
	)

	commandOutput, err = commandexecutorbashoo.Bash().RunOneLiner(ctx, command)
	if err != nil {
		return nil, err
	}

	return commandOutput, nil
}

func (c *LocalGitRepository) HasInitialCommit(ctx context.Context) (hasInitialCommit bool, err error) {
	_, err = c.GetCurrentCommit(ctx)
	if err != nil {
		if errors.Is(err, gitgeneric.ErrGitRepositoryDoesNotExist) { // The repository does not even exist.
			return false, nil
		}

		if errors.Is(err, gitgeneric.ErrGitRepositoryHeadNotFound) { // The repository exists but has no initial commit and therefore no head is found.
			return false, nil
		}

		return false, err
	}

	return true, nil
}

func (l *LocalGitRepository) AddFileByPath(ctx context.Context, pathToAdd string) (err error) {
	if pathToAdd == "" {
		return tracederrors.TracedErrorNil("path")
	}

	worktree, err := l.GetGoGitWorktree()
	if err != nil {
		return err
	}

	_, err = worktree.Add(pathToAdd)
	if err != nil {
		return tracederrors.TracedErrorf("%w", err)
	}

	path, err := l.GetPath()
	if err != nil {
		return err
	}

	logging.LogChangedByCtxf(ctx, "Added file '%s' to git repository '%s' on localhost", pathToAdd, path)

	return nil
}

func (l *LocalGitRepository) AddRemote(ctx context.Context, remoteOptions *gitparameteroptions.GitRemoteAddOptions) (err error) {
	if remoteOptions == nil {
		return tracederrors.TracedError("remoteOptions is nil")
	}

	remoteName, err := remoteOptions.GetRemoteName()
	if err != nil {
		return err
	}

	remoteUrl, err := remoteOptions.GetRemoteUrl()
	if err != nil {
		return err
	}

	repoPath, err := l.GetPath()
	if err != nil {
		return err
	}

	remoteExists, err := l.RemoteConfigurationExists(
		ctx,
		&gitgeneric.GenericGitRemoteConfig{
			RemoteName: remoteName,
			UrlFetch:   remoteUrl,
			UrlPush:    remoteUrl,
		},
	)
	if err != nil {
		return err
	}

	if remoteExists {
		logging.LogInfoByCtxf(ctx, "Remote '%s' as '%s' to repository '%s' already exists.", remoteUrl, remoteName, repoPath)
	} else {
		err = l.RemoveRemoteByName(ctx, remoteName)
		if err != nil {
			return err
		}

		// TODO reimplement without calling the git command.
		_, err = l.RunGitCommand(ctx, []string{"remote", "add", remoteName, remoteUrl})
		if err != nil {
			return err
		}

		logging.LogChangedByCtxf(ctx, "Added remote '%s' as '%s' to repository '%s'.", remoteUrl, remoteName, repoPath)
	}

	return nil
}

func (l *LocalGitRepository) CheckoutBranchByName(ctx context.Context, name string) (err error) {
	if name == "" {
		return tracederrors.TracedErrorEmptyString("name")
	}

	currentBranchName, err := l.GetCurrentBranchName(ctx)
	if err != nil {
		return err
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	if currentBranchName == name {
		logging.LogInfoByCtxf(ctx, "Git repository '%s' on host '%s' is already checked out on branch '%s'.", path, hostDescription, name)
	} else {
		_, err := l.RunGitCommand(ctx, []string{"checkout", name})
		if err != nil {
			return err
		}
		logging.LogChangedByCtxf(ctx, "Git repository '%s' on host '%s' checked out on branch '%s'.", path, hostDescription, name)
	}

	return nil
}

func (l *LocalGitRepository) CloneRepository(ctx context.Context, repository gitinterfaces.GitRepository) (err error) {
	if repository == nil {
		return tracederrors.TracedErrorNil("repository")
	}

	repositoryHostDescription, err := repository.GetHostDescription()
	if err != nil {
		return err
	}

	if repositoryHostDescription != "localhost" {
		return tracederrors.TracedErrorf(
			"Only cloning from local repositories is implemented at the moment but got '%s'",
			repositoryHostDescription,
		)
	}

	pathToClone, err := repository.GetPath()
	if err != nil {
		return err
	}

	return l.CloneRepositoryByPathOrUrl(ctx, pathToClone)
}

func (l *LocalGitRepository) CloneRepositoryByPathOrUrl(ctx context.Context, urlOrPathToClone string) (err error) {
	if urlOrPathToClone == "" {
		return tracederrors.TracedErrorEmptyString("pathToClone")
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Cloning git repository '%s' to '%s' on host '%s' started.", urlOrPathToClone, path, hostDescription)

	isInitialzed, err := l.IsInitialized(ctx)
	if err != nil {
		return err
	}

	if isInitialzed {
		logging.LogInfoByCtxf(ctx, "'%s' is already an initialized git repository on host '%s'. Skip clone.", path, hostDescription)
	} else {
		const isBare = false
		_, err = git.PlainClone(
			path,
			isBare,
			&git.CloneOptions{
				URL: urlOrPathToClone,
			},
		)
		if err != nil {
			if err.Error() == "remote repository is empty" {
				logging.LogInfoByCtxf(ctx, "Remote repository '%s' is empty. Going to add remote for empty repository.", urlOrPathToClone)

				err = l.Init(
					ctx,
					&parameteroptions.CreateRepositoryOptions{
						BareRepository:            isBare,
						InitializeWithEmptyCommit: false,
					})
				if err != nil {
					return err
				}

				_, err = l.SetRemote(ctx, "origin", urlOrPathToClone)
				if err != nil {
					return err
				}
			} else {
				return tracederrors.TracedErrorf(
					"Clone '%s' failed: '%w'",
					urlOrPathToClone,
					err,
				)
			}
		}
	}

	logging.LogInfoByCtxf(ctx, "Cloning git repository '%s' to '%s' on host '%s' finished.", urlOrPathToClone, path, hostDescription)

	return nil
}

func (l *LocalGitRepository) Commit(ctx context.Context, commitOptions *gitparameteroptions.GitCommitOptions) (createdCommit gitinterfaces.GitCommit, err error) {
	if commitOptions == nil {
		return nil, tracederrors.TracedErrorNil("commitOptions")
	}

	worktree, err := l.GetGoGitWorktree()
	if err != nil {
		return nil, err
	}

	commitMessage, err := commitOptions.GetMessage()
	if err != nil {
		return nil, err
	}

	hash, err := worktree.Commit(
		commitMessage,
		&git.CommitOptions{
			AllowEmptyCommits: commitOptions.GetAllowEmpty(),
			All:               commitOptions.CommitAllChanges,
		},
	)
	if err != nil {
		return nil, err
	}

	createdCommit, err = l.GetCommitByGoGitHash(&hash)
	if err != nil {
		return nil, err
	}

	path, err := l.GetLocalPath()
	if err != nil {
		return nil, err
	}

	logging.LogChangedByCtxf(ctx, "Created commit '%s' with hash '%s' in git repository '%s'.", commitMessage, hash.String(), path)

	return createdCommit, nil
}

func (l *LocalGitRepository) CommitHasParentCommitByCommitHash(hash string) (hasParentCommit bool, err error) {
	if hash == "" {
		return false, tracederrors.TracedErrorEmptyString("hash")
	}

	goGitCommit, err := l.GetGoGitCommitByCommitHash(hash)
	if err != nil {
		return false, err
	}

	hasParentCommit = goGitCommit.NumParents() > 0

	return hasParentCommit, nil
}

func (l *LocalGitRepository) CreateBranch(ctx context.Context, createOptions *parameteroptions.CreateBranchOptions) (err error) {
	if createOptions == nil {
		return tracederrors.TracedErrorNil("createOptions")
	}

	name, err := createOptions.GetName()
	if err != nil {
		return err
	}

	branchExists, err := l.BranchByNameExists(ctx, name)
	if err != nil {
		return err
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	if branchExists {
		logging.LogInfoByCtxf(ctx, "Branch '%s' already exists in git repository '%s' on host '%s'.", name, path, hostDescription)
	} else {
		/* TODO implement using native GoGit
		worktree, err := l.GetGoGitWorktree()
		if err != nil {
			return err
		}

		err = worktree.Checkout(&git.CheckoutOptions{
			Create: true,
			Branch: plumbing.ReferenceName("ref/branch/" + name),
		})

		if err != nil {
			return tracederrors.TracedErrorf(
				"Unable to create branch '%s' in git repository '%s' on host '%s': '%w'",
				name,
				path,
				hostDescription,
				err,
			)
		}
		*/
		l.RunGitCommand(ctx, []string{"checkout", "-b", name})

		logging.LogChangedByCtxf(ctx, "Branch '%s' in git repository '%s' on host '%s' created.", name, path, hostDescription)
	}

	return nil
}

func (l *LocalGitRepository) CreateTag(ctx context.Context, options *gitparameteroptions.GitRepositoryCreateTagOptions) (createdTag gitinterfaces.GitTag, err error) {
	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	tagName, err := options.GetTagName()
	if err != nil {
		return nil, err
	}

	goRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	hashToTag := ""
	if options.IsCommitHashSet() {
		hashToTag, err = options.GetCommitHash()
		if err != nil {
			return nil, err
		}
	} else {
		hashToTag, err = l.GetCurrentCommitHash(ctx)
		if err != nil {
			return nil, err
		}
	}

	path, err := l.GetPath()
	if err != nil {
		return nil, err
	}

	createTagOptions := &git.CreateTagOptions{}

	if options.IsTagCommentSet() {
		tagComment, err := options.GetTagComment()
		if err != nil {
			return nil, err
		}
		createTagOptions.Message = tagComment
	} else {
		createTagOptions.Message = tagName
	}

	logging.LogInfoByCtxf(ctx, "Going to create tag '%s' on commit '%s' in local git repository '%s'.", tagName, hashToTag, path)

	goHash, err := l.GetGoGitHashFromHashString(hashToTag)
	if err != nil {
		return nil, err
	}

	_, err = goRepo.CreateTag(
		tagName,
		*goHash,
		createTagOptions,
	)
	if err != nil {
		return nil, tracederrors.TracedErrorf(
			"Creating tag failed: %w",
			err,
		)
	}

	logging.LogChangedByCtxf(ctx, "Created tag '%s' in local git repository '%s'.", tagName, path)

	createdTag, err = l.GetTagByName(tagName)
	if err != nil {
		return nil, err
	}

	return createdTag, nil
}

func (l *LocalGitRepository) DeleteBranchByName(ctx context.Context, name string) (err error) {
	if name == "" {
		return tracederrors.TracedErrorEmptyString("name")
	}

	branchExists, err := l.BranchByNameExists(ctx, name)
	if err != nil {
		return err
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	if branchExists {
		_, err := l.RunGitCommand(ctx, []string{"branch", "-D", name})
		if err != nil {
			return err
		}

		/* TODO implement using native go git
		goGitRepo, err := l.GetAsGoGitRepository()
		if err != nil {
			return err
		}

		err = goGitRepo.DeleteBranch("refs/heads/" + name)
		if err != nil {
			return tracederrors.TracedErrorf(
				"Delete branch '%s' in git repository '%s' on host '%s' failed: '%w'",
				name,
				path,
				hostDescription,
				err,
			)
		}
		*/

		logging.LogChangedByCtxf(ctx, "Branch '%s' in git repository '%s' on host '%s' deleted.", name, path, hostDescription)
	} else {
		logging.LogInfoByCtxf(ctx, "Branch '%s' in git repository '%s' on host '%s' is already absent. Skip delete.", name, path, hostDescription)
	}

	return nil
}

func (l *LocalGitRepository) Fetch(ctx context.Context) (err error) {
	_, err = l.RunGitCommand(ctx, []string{"fetch"})
	if err != nil {
		return err
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	logging.LogChangedByCtxf(ctx, "Fetched git repository '%s' on host '%s'", path, hostDescription)

	return nil
}

func (l *LocalGitRepository) FileByPathExists(ctx context.Context, path string) (exists bool, err error) {
	if path == "" {
		return false, tracederrors.TracedErrorEmptyString(path)
	}

	return l.FileInDirectoryExists(ctx, path)
}

func (l *LocalGitRepository) GetAsGoGitRepository() (goGitRepository *git.Repository, err error) {
	repoPath, err := l.GetLocalPath()
	if err != nil {
		return nil, err
	}

	goGitRepository, err = git.PlainOpen(repoPath)
	if err != nil {
		if errors.Is(err, git.ErrRepositoryNotExists) {
			ret := tracederrors.TracedErrorf("%w: repoPath='%s'", gitgeneric.ErrGitRepositoryDoesNotExist, repoPath)
			return nil, tracederrors.AddErrorToUnwrapToTracedError(ret, err)
		}
		return nil, tracederrors.TracedErrorf("%w: repoPath='%s'", err, repoPath)
	}

	if goGitRepository == nil {
		return nil, tracederrors.TracedError("goGitRepository is nil after evaluation.")
	}

	return goGitRepository, nil
}

func (l *LocalGitRepository) GetAsLocalGitRepository() (localGitRepository *LocalGitRepository, err error) {
	localPath, err := l.GetLocalPath()
	if err != nil {
		return nil, err
	}

	localGitRepository, err = GetLocalGitRepositoryByPath(localPath)
	if err != nil {
		return nil, err
	}

	return localGitRepository, nil
}

func (l *LocalGitRepository) GetAuthorEmailByCommitHash(hash string) (authorEmail string, err error) {
	if hash == "" {
		return "", tracederrors.TracedErrorEmptyString("hash")
	}

	goGitCommit, err := l.GetGoGitCommitByCommitHash(hash)
	if err != nil {
		return "", err
	}

	authorEmail = goGitCommit.Author.Email

	return authorEmail, nil
}

func (l *LocalGitRepository) GetAuthorStringByCommitHash(hash string) (authorString string, err error) {
	if hash == "" {
		return "", tracederrors.TracedErrorEmptyString(hash)
	}

	goGitCommit, err := l.GetGoGitCommitByCommitHash(hash)
	if err != nil {
		return "", err
	}

	authorString = goGitCommit.Author.String()

	return authorString, nil
}

func (l *LocalGitRepository) GetCommitAgeDurationByCommitHash(hash string) (ageDuration *time.Duration, err error) {
	if hash == "" {
		return nil, tracederrors.TracedErrorEmptyString("hash")
	}

	commitTime, err := l.GetCommitTimeByCommitHash(hash)
	if err != nil {
		return nil, err
	}

	ageDurationNonPtr := time.Since(*commitTime)
	ageDuration = &ageDurationNonPtr

	return ageDuration, nil
}

func (l *LocalGitRepository) GetCommitAgeSecondsByCommitHash(hash string) (ageSeconds float64, err error) {
	if hash == "" {
		return -1, tracederrors.TracedErrorEmptyString("hash")
	}

	ageDuration, err := l.GetCommitAgeDurationByCommitHash(hash)
	if err != nil {
		return -1, err
	}

	ageSeconds = ageDuration.Seconds()

	return ageSeconds, nil
}

func (l *LocalGitRepository) GetCommitByGoGitCommit(goGitCommit *object.Commit) (gitinterfaces.GitCommit, error) {
	if goGitCommit == nil {
		return nil, tracederrors.TracedErrorNil("goGitCommit")
	}

	hash := goGitCommit.Hash

	gitCommit, err := l.GetCommitByGoGitHash(&hash)
	if err != nil {
		return nil, err
	}

	return gitCommit, nil
}

func (l *LocalGitRepository) GetCommitByGoGitHash(goGitHash *plumbing.Hash) (gitinterfaces.GitCommit, error) {
	if goGitHash == nil {
		return nil, tracederrors.TracedErrorNil("goGitHash")
	}

	gitCommit := gitgeneric.NewGitCommit()

	err := gitCommit.SetGitRepo(l)
	if err != nil {
		return nil, err
	}

	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	commitObject, err := goGitRepo.CommitObject(*goGitHash)
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w", err)
	}

	err = gitCommit.SetHash(commitObject.Hash.String())
	if err != nil {
		return nil, err
	}

	return gitCommit, nil
}

func (l *LocalGitRepository) GetCommitByGoGitReference(goGitReference *plumbing.Reference) (gitCommit gitinterfaces.GitCommit, err error) {
	if goGitReference == nil {
		return nil, tracederrors.TracedErrorNil("goGitReference")
	}

	hash := goGitReference.Hash()

	gitCommit, err = l.GetCommitByGoGitHash(&hash)
	if err != nil {
		return nil, err
	}

	return gitCommit, nil
}

func (l *LocalGitRepository) GetCommitMessageByCommitHash(hash string) (commitMessage string, err error) {
	if hash == "" {
		return "", tracederrors.TracedErrorEmptyString("hash")
	}

	g, err := l.GetGoGitCommitByCommitHash(hash)
	if err != nil {
		return "", err
	}

	commitMessage = g.Message

	return commitMessage, nil
}

func (l *LocalGitRepository) GetCommitParentsByCommitHash(ctx context.Context, hash string, options *parameteroptions.GitCommitGetParentsOptions) (commitParents []gitinterfaces.GitCommit, err error) {
	if hash == "" {
		return nil, tracederrors.TracedErrorEmptyString("hash")
	}

	if options == nil {
		return nil, tracederrors.TracedErrorNil("options")
	}

	goGitCommit, err := l.GetGoGitCommitByCommitHash(hash)
	if err != nil {
		return nil, err
	}

	parents := goGitCommit.Parents()
	defer parents.Close()

	for {
		parentToAdd, err := parents.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, tracederrors.TracedErrorf("Unable to get next parent: %w", err)
		}

		toAdd, err := l.GetCommitByGoGitCommit(parentToAdd)
		if err != nil {
			return nil, err
		}

		commitParents = append(commitParents, toAdd)

		if options.IncludeParentsOfParents {
			additionalParents, err := toAdd.GetParentCommits(ctx,
				&parameteroptions.GitCommitGetParentsOptions{
					IncludeParentsOfParents: true,
				},
			)
			if err != nil {
				return nil, err
			}

			commitParents = append(commitParents, additionalParents...)
		}
	}

	logging.LogInfoByCtxf(ctx, "Collected '%d' parent commits for commit '%s'.", len(commitParents), hash)

	return commitParents, nil
}

func (l *LocalGitRepository) GetCommitTimeByCommitHash(hash string) (commitTime *time.Time, err error) {
	if hash == "" {
		return nil, tracederrors.TracedErrorEmptyString("hash")
	}

	goGitCommit, err := l.GetGoGitCommitByCommitHash(hash)
	if err != nil {
		return nil, err
	}

	commitTime = &(goGitCommit.Author.When)

	return commitTime, nil
}

func (l *LocalGitRepository) GetCurrentBranchName(ctx context.Context) (branchName string, err error) {
	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return "", err
	}

	head, err := goGitRepo.Head()
	if err != nil {
		return "", tracederrors.TracedErrorf("Unable to get head: '%w'", err)
	}
	branchName = head.String()
	branchName = stringsutils.SplitAndGetLastElement(branchName, " ")
	branchName = stringsutils.SplitAndGetLastElement(branchName, "/")
	branchName = strings.TrimSpace(branchName)

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return "", err
	}

	if branchName == "" {
		return "", tracederrors.TracedErrorf(
			"Unable to get branch name for git repository '%s' on host '%s'. branchName is empty string after evaluation.",
			path,
			hostDescription,
		)
	}

	logging.LogInfoByCtxf(ctx, "Branch '%s' is currently checked out in git repository '%s' on host '%s'.", branchName, path, hostDescription)

	return branchName, nil
}

func (l *LocalGitRepository) GetCurrentCommit(ctx context.Context) (gitinterfaces.GitCommit, error) {
	head, err := l.GetGoGitHead()
	if err != nil {
		return nil, err
	}

	gitCommit, err := l.GetCommitByGoGitReference(head)
	if err != nil {
		return nil, err
	}

	hash, err := gitCommit.GetHash(ctx)
	if err != nil {
		return nil, err
	}

	path, err := l.GetPath()
	if err != nil {
		return nil, err
	}

	logging.LogInfof(
		"Current commit in local git repository '%s' has hash '%s'.",
		path,
		hash,
	)

	return gitCommit, nil
}

func (l *LocalGitRepository) GetCurrentCommitGoGitHash(ctx context.Context) (hash *plumbing.Hash, err error) {
	currentHashBytes, err := l.GetCurrentCommitHashAsBytes(ctx)
	if err != nil {
		return nil, err
	}

	hashValue := plumbing.Hash(currentHashBytes)

	return &hashValue, nil
}

func (l *LocalGitRepository) GetCurrentCommitHash(ctx context.Context) (commitHash string, err error) {
	commit, err := l.GetCurrentCommit(ctx)
	if err != nil {
		return "", err
	}

	commitHash, err = commit.GetHash(ctx)
	if err != nil {
		return "", err
	}

	return commitHash, nil
}

func (l *LocalGitRepository) GetCurrentCommitHashAsBytes(ctx context.Context) (hash []byte, err error) {
	currentHash, err := l.GetCurrentCommitHash(ctx)
	if err != nil {
		return nil, err
	}

	return stringsutils.HexStringToBytes(currentHash)
}

func (l *LocalGitRepository) GetDirectoryByPath(ctx context.Context, pathToSubDir ...string) (subDir filesinterfaces.Directory, err error) {
	if len(pathToSubDir) <= 0 {
		return nil, tracederrors.TracedError("pathToSubdir has no elements")
	}

	return l.LocalDirectory.GetDirectoryByPath(ctx, pathToSubDir...)
}

func (l *LocalGitRepository) GetGitStatusOutput(ctx context.Context) (output string, err error) {
	output, err = l.RunGitCommandAndGetStdout(ctx, []string{"status"})
	if err != nil {
		return "", err
	}

	return output, nil
}

func (l *LocalGitRepository) GetGitlabCiYamlFile() (gitlabCiYamlFile *gitlabciyaml.GitlabCiYamlFile, err error) {
	ciYamlFile, err := l.GetFileInDirectory(gitlabservice.Gitlab().GetDefaultGitlabCiYamlFileName())
	if err != nil {
		return nil, err
	}

	gitlabCiYamlFile, err = gitlabciyaml.GetGitlabCiYamlFileByFile(ciYamlFile)
	if err != nil {
		return nil, err
	}

	return gitlabCiYamlFile, nil
}

func (l *LocalGitRepository) GetGoGitCommitByCommitHash(hash string) (goGitCommit *object.Commit, err error) {
	if hash == "" {
		return nil, tracederrors.TracedErrorEmptyString("hash")
	}

	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	pHash := plumbing.NewHash(hash)

	goGitCommit, err = goGitRepo.CommitObject(pHash)
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w", err)
	}

	return goGitCommit, err
}

func (l *LocalGitRepository) GetGoGitConfig() (config *config.Config, err error) {
	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	config, err = goGitRepo.Config()
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w", err)
	}

	if config == nil {
		return nil, tracederrors.TracedError("config is nil after evaluation")
	}

	return config, nil
}

func (l *LocalGitRepository) GetGoGitHashFromHashString(hashString string) (hash *plumbing.Hash, err error) {
	if hashString == "" {
		return nil, tracederrors.TracedErrorNil("hashString")
	}

	hashBytes, err := stringsutils.HexStringToBytes(hashString)
	if err != nil {
		return nil, err
	}

	hashValue := plumbing.Hash(hashBytes)

	return &hashValue, err
}

func (l *LocalGitRepository) GetGoGitHead() (head *plumbing.Reference, err error) {
	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	head, err = goGitRepo.Head()
	if err != nil {
		if errors.Is(err, plumbing.ErrReferenceNotFound) {
			ret := tracederrors.TracedErrorf("%w", gitgeneric.ErrGitRepositoryHeadNotFound)
			return nil, tracederrors.AddErrorToUnwrapToTracedError(ret, err)
		}
		return nil, tracederrors.TracedErrorf("%w", err)
	}

	return head, nil
}

func (l *LocalGitRepository) GetGoGitWorktree() (worktree *git.Worktree, err error) {
	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	worktree, err = goGitRepo.Worktree()
	if err != nil {
		return nil, tracederrors.TracedErrorf("%w", err)
	}

	return worktree, nil
}

func (l *LocalGitRepository) GetHashByTagName(tagName string) (hash string, err error) {
	if tagName == "" {
		return "", err
	}

	nativeRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return "", err
	}

	nativeTagObjects, err := nativeRepo.TagObjects()
	if err != nil {
		return "", tracederrors.TracedErrorf(
			"Unable to get native tags: %w",
			err,
		)
	}
	defer nativeTagObjects.Close()

	for {
		tag, err := nativeTagObjects.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return "", tracederrors.TracedErrorf(
				"Unable to get next tag: '%w'",
				err,
			)
		}

		name := tag.Name
		name = strings.TrimPrefix(name, "refs/tags/")

		if tagName == name {
			hash = string(tag.Target.String())

			if hash == "" {
				return "", tracederrors.TracedError(
					"hash is empty string after evaluation.",
				)
			}

			return hash, nil
		}
	}

	path, err := l.GetPath()
	if err != nil {
		return "", err
	}

	return "", tracederrors.TracedErrorf(
		"Unable to get hash for tag '%s' in local git repository '%s'.",
		tagName,
		path,
	)
}

func (l *LocalGitRepository) GetRemoteConfigs(ctx context.Context) (remoteConfigs []gitinterfaces.GitRemoteConfig, err error) {
	// TODO reimplement without calling the git binary.
	output, err := l.RunGitCommand(ctx, []string{"remote", "-v"})
	if err != nil {
		return nil, err
	}

	outputLines, err := output.GetStdoutAsLines(false)
	if err != nil {
		return nil, err
	}

	remoteConfigs = []gitinterfaces.GitRemoteConfig{}
	for _, line := range outputLines {
		line = strings.TrimSpace(line)
		if len(line) <= 0 {
			continue
		}

		lineCleaned := strings.ReplaceAll(line, "\t", " ")

		splitted := stringsutils.SplitAtSpacesAndRemoveEmptyStrings(lineCleaned)
		if len(splitted) != 3 {
			return nil, tracederrors.TracedErrorf("Unable to parse '%s' as remote. splitted is '%v'", line, splitted)
		}

		remoteName := splitted[0]
		remoteUrl := splitted[1]
		remoteDirection := splitted[2]

		var remoteToModify gitinterfaces.GitRemoteConfig = nil
		for _, existingRemote := range remoteConfigs {
			existingRemoteName, _ := existingRemote.GetRemoteName()
			if existingRemoteName == remoteName {
				remoteToModify = existingRemote
			}
		}

		if remoteToModify == nil {
			remoteToAdd := &gitgeneric.GenericGitRemoteConfig{}
			remoteToAdd.RemoteName = remoteName
			remoteConfigs = append(remoteConfigs, remoteToAdd)
			remoteToModify = remoteToAdd
		}

		if remoteDirection == "(fetch)" {
			err = remoteToModify.SetUrlFetch(remoteUrl)
			if err != nil {
				return nil, err
			}
		} else if remoteDirection == "(push)" {
			err = remoteToModify.SetUrlPush(remoteUrl)
			if err != nil {
				return nil, err
			}
		} else {
			return nil, tracederrors.TracedErrorf("Unknown remoteDirection='%s'", remoteDirection)
		}
	}

	return remoteConfigs, nil
}

func (l *LocalGitRepository) GetRootDirectory(ctx context.Context) (rootDirectory filesinterfaces.Directory, err error) {
	rootDirectoryPath, err := l.GetRootDirectoryPath(ctx)
	if err != nil {
		return nil, err
	}

	rootDirectory, err = nativefilesoo.NewDirectoryByPath(rootDirectoryPath)
	if err != nil {
		return nil, err
	}

	return rootDirectory, nil
}

func (l *LocalGitRepository) GetRootDirectoryPath(ctx context.Context) (rootDirectoryPath string, err error) {
	pathToCheck, err := l.GetLocalPath()
	if err != nil {
		return "", err
	}

	searchedFromPath := pathToCheck

	for {
		localDirToCheck, err := nativefilesoo.NewDirectoryByPath(pathToCheck)
		if err != nil {
			return "", nil
		}

		localPathToCheck, err := localDirToCheck.GetLocalPath()
		if err != nil {
			return "", nil
		}

		if localPathToCheck == "" || localPathToCheck == "/" {
			return "", tracederrors.TracedErrorf("Not inside a git repository. Searched from '%s'", searchedFromPath)
		}

		// local git repository
		dotGitExists, err := localDirToCheck.SubDirectoryExists(contextutils.WithSilent(ctx), ".git")
		if err != nil {
			return "", nil
		}

		if dotGitExists {
			return pathToCheck, nil
		}

		// bare git repository
		if filepath.Base(localPathToCheck) != ".git" {
			refsExists, err := localDirToCheck.SubDirectoryExists(contextutils.WithSilent(ctx), "refs")
			if err != nil {
				return "", nil
			}

			objectsExists, err := localDirToCheck.SubDirectoryExists(contextutils.WithSilent(ctx), "objects")
			if err != nil {
				return "", nil
			}

			if refsExists && objectsExists {
				return pathToCheck, nil
			}
		}

		pathToCheck = filepath.Dir(pathToCheck)
	}
}

func (l *LocalGitRepository) GetTagByName(tagName string) (tag gitinterfaces.GitTag, err error) {

	if tagName == "" {
		return nil, tracederrors.TracedErrorEmptyString("tagName")
	}

	tagToReturn := gitgeneric.NewGitRepositoryTag()

	err = tagToReturn.SetName(tagName)
	if err != nil {
		return nil, err
	}

	err = tagToReturn.SetGitRepository(l)
	if err != nil {
		return nil, err
	}

	return tagToReturn, nil
}

func (l *LocalGitRepository) GitlabCiYamlFileExists(ctx context.Context) (gitlabCiYamlFileExists bool, err error) {
	gitlabCiYamlFile, err := l.GetGitlabCiYamlFile()
	if err != nil {
		return false, err
	}

	gitlabCiYamlFileExists, err = gitlabCiYamlFile.Exists(ctx)
	if err != nil {
		return false, err
	}

	return gitlabCiYamlFileExists, nil
}

func (l *LocalGitRepository) HasNoUncommittedChanges(ctx context.Context) (hasUncommittedChanges bool, err error) {
	hasUncommittedChanges, err = l.HasUncommittedChanges(ctx)
	if err != nil {
		return false, err
	}

	return !hasUncommittedChanges, nil
}

func (l *LocalGitRepository) HasUncommittedChanges(ctx context.Context) (hasUncommittedChanges bool, err error) {
	worktree, err := l.GetGoGitWorktree()
	if err != nil {
		return false, err
	}

	gitStatus, err := worktree.Status()
	if err != nil {
		return false, err
	}

	if !gitStatus.IsClean() {
		hasUncommittedChanges = true
	}

	path, err := l.GetPath()
	if err != nil {
		return false, err
	}

	if hasUncommittedChanges {
		logging.LogInfoByCtxf(ctx, "Local git repository '%s' has uncommited changes.", path)
	} else {
		logging.LogInfoByCtxf(ctx, "Local git repository '%s' has no uncommited changes.", path)
	}

	return hasUncommittedChanges, nil
}

func (l *LocalGitRepository) Init(ctx context.Context, options *parameteroptions.CreateRepositoryOptions) (err error) {
	if options == nil {
		return tracederrors.TracedErrorNil("options")
	}

	repoPath, err := l.GetLocalPath()
	if err != nil {
		return err
	}

	isInitialized, err := l.IsInitialized(ctx)
	if err != nil {
		return err
	}

	if isInitialized {
		logging.LogInfoByCtxf(ctx, "Local git repository '%s' is already initialized.", repoPath)
	} else {
		_, err = git.PlainInit(repoPath, options.BareRepository)
		if err != nil {
			return tracederrors.TracedErrorf("%w", err)
		}
		logging.LogChangedByCtxf(ctx, "Local git repository '%s' is initialized.", repoPath)
	}

	if options.InitializeWithEmptyCommit {
		hasInitialCommit, err := l.HasInitialCommit(ctx)
		if err != nil {
			return err
		}

		if !hasInitialCommit {
			if options.BareRepository {
				temporaryRepository, err := GitRepositories().CloneGitRepositoryToTemporaryDirectory(ctx, l)
				if err != nil {
					return err
				}
				defer temporaryRepository.Delete(ctx, &filesoptions.DeleteOptions{})

				err = temporaryRepository.SetGitConfig(
					ctx,
					&gitparameteroptions.GitConfigSetOptions{
						Name:  "asciichgolangpublic git repo initializer",
						Email: "asciichgolangpublic@example.net",
					},
				)
				if err != nil {
					return err
				}

				_, err = temporaryRepository.CommitAndPush(
					ctx,
					&gitparameteroptions.GitCommitOptions{
						Message:    "Initial empty commit during repo initialization",
						AllowEmpty: true,
					},
				)
				if err != nil {
					return err
				}

				logging.LogChangedByCtxf(ctx, "Initialized bare repository '%s' with an empty commit.", repoPath)
			} else {
				if options.InitializeWithDefaultAuthor {
					err = l.SetGitConfig(
						ctx,
						&gitparameteroptions.GitConfigSetOptions{
							Name:  gitgeneric.GitRepositryDefaultAuthorName(),
							Email: gitgeneric.GitRepositryDefaultAuthorEmail(),
						},
					)
					if err != nil {
						return err
					}
				}

				if options.InitializeWithEmptyCommit {
					_, err = l.Commit(
						ctx,
						&gitparameteroptions.GitCommitOptions{
							Message:    gitgeneric.GitRepositoryDefaultCommitMessageForInitializeWithEmptyCommit(),
							AllowEmpty: true,
						},
					)
					if err != nil {
						return err
					}
				}

				logging.LogChangedByCtxf(ctx, "Initialized local repository '%s' with an empty commit.", repoPath)
			}
		}
	}

	if !options.BareRepository {
		if options.InitializeWithDefaultAuthor {
			err = l.SetGitConfig(
				ctx,
				&gitparameteroptions.GitConfigSetOptions{
					Name:  "asciichgolangpublic git repo initializer",
					Email: "asciichgolangpublic@example.net",
				},
			)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func (l *LocalGitRepository) IsBareRepository(ctx context.Context) (isBareRepository bool, err error) {

	config, err := l.GetGoGitConfig()
	if err != nil {
		return false, err
	}

	isBareRepository = config.Core.IsBare

	repoRoot, err := l.GetPath()
	if err != nil {
		return false, err
	}

	if isBareRepository {
		logging.LogInfoByCtxf(ctx, "Git repository '%s' is a bare repository.", repoRoot)
	} else {
		logging.LogInfoByCtxf(ctx, "Git repository '%s' is not a bare repository.", repoRoot)
	}

	return isBareRepository, nil
}

func (l *LocalGitRepository) IsGitRepository(ctx context.Context) (isGitRepository bool, err error) {
	isInitialited, err := l.IsInitialized(ctx)
	if err != nil {
		return false, err
	}

	return isInitialited, nil
}

func (l *LocalGitRepository) IsInitialized(ctx context.Context) (isInitialized bool, err error) {
	isInitialized = true

	_, err = l.GetAsGoGitRepository()
	if err != nil {
		if errors.Is(err, gitgeneric.ErrGitRepositoryDoesNotExist) {
			isInitialized = false
		} else {
			return false, err
		}
	}

	path, err := l.GetPath()
	if err != nil {
		return false, err
	}

	if isInitialized {
		logging.LogInfoByCtxf(ctx, "Directory '%s' is an initialized git repository.", path)
	} else {
		logging.LogInfoByCtxf(ctx, "Directory '%s' is not an initialized git repository.", path)
	}

	return isInitialized, nil
}

func (l *LocalGitRepository) ListBranchNames(ctx context.Context) (branchNames []string, err error) {
	goRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	branches, err := goRepo.Branches()
	if err != nil {
		return nil, err
	}
	defer branches.Close()

	branchNames = []string{}
	for {
		branch, err := branches.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return nil, tracederrors.TracedErrorf("Unable to get next parent: %w", err)
		}

		nameToAdd := branch.Name().String()
		nameToAdd = strings.TrimPrefix(nameToAdd, "refs/heads/")

		branchNames = append(branchNames, nameToAdd)
	}

	sort.Strings(branchNames)

	path, hostDescripton, err := l.GetPathAndHostDescription()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Found '%d' branches in git repository '%s' on host '%s'.", len(branchNames), path, hostDescripton)

	return branchNames, nil
}

func (l *LocalGitRepository) ListTagNames(ctx context.Context) (tagNames []string, err error) {
	nativeRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	tags, err := nativeRepo.Tags()
	if err != nil {
		return nil, tracederrors.TracedErrorf(
			"Unable to get native tags: %w",
			err,
		)
	}
	defer tags.Close()

	tagNames = []string{}
	for {
		tag, err := tags.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, tracederrors.TracedErrorf(
				"Unable to get next tag: '%w'",
				err,
			)
		}

		toAdd := tag.Name().String()

		toAdd = strings.TrimPrefix(toAdd, "refs/tags/")

		tagNames = append(tagNames, toAdd)
	}

	sort.Strings(tagNames)

	return tagNames, nil
}

func (l *LocalGitRepository) ListTags(ctx context.Context) (tags []gitinterfaces.GitTag, err error) {
	tagNames, err := l.ListTagNames(ctx)
	if err != nil {
		return nil, err
	}

	tags = []gitinterfaces.GitTag{}
	for _, name := range tagNames {
		toAdd, err := l.GetTagByName(name)
		if err != nil {
			return nil, err
		}

		tags = append(tags, toAdd)
	}

	return tags, nil
}

func (l *LocalGitRepository) ListTagsForCommitHash(ctx context.Context, hash string) (tags []gitinterfaces.GitTag, err error) {
	if hash == "" {
		return nil, tracederrors.TracedErrorEmptyString("hash")
	}

	nativeRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	nativeTagObjects, err := nativeRepo.TagObjects()
	if err != nil {
		return nil, tracederrors.TracedErrorf(
			"Unable to get native tags: %w",
			err,
		)
	}
	defer nativeTagObjects.Close()

	tags = []gitinterfaces.GitTag{}
	for {
		tag, err := nativeTagObjects.Next()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			return nil, tracederrors.TracedErrorf(
				"Unable to get next tag: '%w'",
				err,
			)
		}

		if tag.Target.String() == hash {
			nameToAdd := strings.TrimPrefix(tag.Name, "refs/tags/")

			toAdd, err := l.GetTagByName(nameToAdd)
			if err != nil {
				return nil, err
			}

			tags = append(tags, toAdd)
		}
	}

	return tags, nil
}

func (l *LocalGitRepository) Pull(ctx context.Context) (err error) {
	worktree, err := l.GetGoGitWorktree()
	if err != nil {
		return err
	}

	alreadyUpToDate := false
	err = worktree.Pull(&git.PullOptions{})
	if err != nil {
		if errors.Is(err, git.NoErrAlreadyUpToDate) {
			alreadyUpToDate = true
		} else {
			return tracederrors.TracedErrorf("%w", err)
		}
	}

	repoPath, err := l.GetPath()
	if err != nil {
		return err
	}

	if alreadyUpToDate {
		logging.LogInfoByCtxf(ctx, "Pull git repository '%s'. Already up to date.", repoPath)
	} else {
		logging.LogInfoByCtxf(ctx, "Pulled git repository '%s'.", repoPath)
	}

	return nil
}
func (l *LocalGitRepository) PullFromRemote(ctx context.Context, pullOptions *gitparameteroptions.GitPullFromRemoteOptions) (err error) {
	if pullOptions == nil {
		return tracederrors.TracedError("pullOptions not set")
	}

	remoteName, err := pullOptions.GetRemoteName()
	if err != nil {
		return err
	}

	branchName, err := pullOptions.GetBranchName()
	if err != nil {
		return err
	}

	if len(remoteName) <= 0 {
		return tracederrors.TracedError("remoteName is empty string")
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Pull git repository '%s' on host '%s' from remote '%s' branch '%s' started.", path, hostDescription, remoteName, branchName)

	// TODO implement without calling the git binary.
	_, err = l.RunGitCommand(
		ctx,
		[]string{"pull", remoteName, branchName},
	)
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Pull git repository '%s' on host '%s' from remote '%s' branch '%s' finished.", path, hostDescription, remoteName, branchName)

	return nil
}

func (l *LocalGitRepository) PullUsingGitCli(ctx context.Context) (err error) {
	_, err = l.RunGitCommand(ctx, []string{"pull"})
	if err != nil {
		return err
	}

	return nil
}

func (l *LocalGitRepository) Push(ctx context.Context) (err error) {
	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return err
	}

	err = goGitRepo.Push(&git.PushOptions{})
	alreadyUpToDate := false
	if err != nil {
		if errors.Is(err, git.NoErrAlreadyUpToDate) {
			alreadyUpToDate = true
		} else {
			return tracederrors.TracedErrorf("local git repository push failed: %w", err)
		}
	}

	repoPath, err := l.GetPath()
	if err != nil {
		return err
	}

	if alreadyUpToDate {
		logging.LogInfoByCtxf(ctx, "Push git repository '%s'. Already up to date.", repoPath)
	} else {
		logging.LogInfoByCtxf(ctx, "Pushed git repository '%s'.", repoPath)
	}

	return nil
}

func (l *LocalGitRepository) PushTagsToRemote(ctx context.Context, remoteName string) (err error) {
	if len(remoteName) <= 0 {
		return tracederrors.TracedError("remoteName is empty string")
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	// TODO: Implemnet without calling git binary
	_, err = l.RunGitCommand(ctx, []string{"push", remoteName, "--tags"})
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Pushed tags of git repository '%s' on host '%s' to remote '%s'.", path, hostDescription, remoteName)

	return nil
}

func (l *LocalGitRepository) PushToRemote(ctx context.Context, remoteName string) (err error) {
	if len(remoteName) <= 0 {
		return tracederrors.TracedError("remoteName is empty string")
	}

	// TODO: Implement without calling git binary
	_, err = l.RunGitCommand(ctx, []string{"push", remoteName})
	if err != nil {
		return err
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	logging.LogInfoByCtxf(ctx, "Pushed git repository '%s' on host '%s' to remote '%s'.", path, hostDescription, remoteName)

	return nil
}

func (l *LocalGitRepository) RemoteByNameExists(ctx context.Context, remoteName string) (remoteExists bool, err error) {
	if len(remoteName) <= 0 {
		return false, fmt.Errorf("remoteName is empty string")
	}

	remoteConfigs, err := l.GetRemoteConfigs(ctx)
	if err != nil {
		return false, err
	}

	for _, toCheck := range remoteConfigs {
		toCheckRemoteName, _ := toCheck.GetRemoteName()
		if toCheckRemoteName == remoteName {
			return true, nil
		}
	}

	return false, nil
}

func (l *LocalGitRepository) RemoteConfigurationExists(ctx context.Context, config gitinterfaces.GitRemoteConfig) (exists bool, err error) {
	if config == nil {
		return false, tracederrors.TracedError("config is nil")
	}

	remoteConfigs, err := l.GetRemoteConfigs(ctx)
	if err != nil {
		return false, err
	}

	for _, toCheck := range remoteConfigs {
		if config.Equals(toCheck) {
			return true, nil
		}
	}

	return false, nil
}

func (l *LocalGitRepository) RemoveRemoteByName(ctx context.Context, remoteNameToRemove string) (err error) {
	if len(remoteNameToRemove) <= 0 {
		return tracederrors.TracedError("remoteNameToRemove is empty string")
	}

	remoteExists, err := l.RemoteByNameExists(ctx, remoteNameToRemove)
	if err != nil {
		return err
	}

	repoDirPath, err := l.GetPath()
	if err != nil {
		return err
	}

	if remoteExists {
		// TODO: reimplement without calling the git binary.
		_, err := l.RunGitCommand(ctx, []string{"remote", "remove", remoteNameToRemove})
		if err != nil {
			return err
		}

		logging.LogChangedByCtxf(ctx, "Remote '%s' for repository '%s' removed.", remoteNameToRemove, repoDirPath)
	} else {
		logging.LogInfoByCtxf(ctx, "Remote '%s' for repository '%s' already deleted.", remoteNameToRemove, repoDirPath)
	}

	return nil
}

func (l *LocalGitRepository) RunGitCommandAndGetStdout(ctx context.Context, gitCommand []string) (commandOutput string, err error) {
	if len(gitCommand) <= 0 {
		return "", tracederrors.TracedError("gitCommand is empty")
	}

	output, err := l.RunGitCommand(ctx, gitCommand)
	if err != nil {
		return "", err
	}

	commandOutput, err = output.GetStdoutAsString()
	if err != nil {
		return "", err
	}

	return commandOutput, nil
}

func (l *LocalGitRepository) SetGitConfig(ctx context.Context, options *gitparameteroptions.GitConfigSetOptions) (err error) {
	if options == nil {
		return tracederrors.TracedErrorNil("options")
	}

	repoPath, err := l.GetLocalPath()
	if err != nil {
		return err
	}

	config, err := l.GetGoGitConfig()
	if err != nil {
		return err
	}

	rewriteNeeded := false
	if options.IsEmailSet() {
		email, err := options.GetEmail()
		if err != nil {
			return err
		}

		if config.Author.Email == email {
			logging.LogInfof("Email in git config of local repository '%s' is already '%s'.", repoPath, email)
		} else {
			config.Author.Email = email
			rewriteNeeded = true
			logging.LogChangedf("Set email in git config of local repository '%s' to '%s'.", repoPath, email)
		}
	}

	if options.IsNameSet() {
		name, err := options.GetName()
		if err != nil {
			return err
		}

		if config.Author.Name == name {
			logging.LogInfof("Author name in git config of local repository '%s' is already '%s'.", repoPath, name)
		} else {
			config.Author.Name = name
			rewriteNeeded = true
			logging.LogChangedf("Set author name in git config of local repository '%s' to '%s'.", repoPath, name)
		}
	}

	if rewriteNeeded {
		err = l.SetGitConfigByGoGitConfig(ctx, config)
		if err != nil {
			return err
		}
	}

	return nil
}

func (l *LocalGitRepository) SetGitConfigByGoGitConfig(ctx context.Context, config *config.Config) (err error) {
	if config == nil {
		return tracederrors.TracedErrorNil("config")
	}

	outFile, err := l.GetFileInDirectory(".git", "config")
	if err != nil {
		return err
	}

	configData, err := config.Marshal()
	if err != nil {
		return tracederrors.TracedErrorf("%w", err)
	}

	err = outFile.WriteBytes(contextutils.WithSilent(ctx), configData, &filesoptions.WriteOptions{})
	if err != nil {
		return err
	}

	path, err := l.GetLocalPath()
	if err != nil {
		return err
	}

	logging.LogChangedByCtxf(ctx, "Wrote git config of local git repository '%s'.", path)

	return nil
}

func (l *LocalGitRepository) SetRemote(ctx context.Context, remoteName string, remotUrl string) (remote *nativegitoo.LocalGitRemote, err error) {
	if remoteName == "" {
		return nil, tracederrors.TracedErrorEmptyString("remoteName")
	}

	if remotUrl == "" {
		return nil, tracederrors.TracedErrorEmptyString("remotUrl")
	}

	goGitRepo, err := l.GetAsGoGitRepository()
	if err != nil {
		return nil, err
	}

	nativeRemote, err := goGitRepo.CreateRemote(&config.RemoteConfig{
		Name: remoteName,
		URLs: []string{remotUrl},
	})
	if err != nil {
		return nil, tracederrors.TracedErrorf("Create remote failed: '%w'", err)
	}

	remote, err = nativegitoo.NewLocalGitRemoteByNativeGoGitRemote(nativeRemote)
	if err != nil {
		return nil, err
	}

	localPath, err := l.GetLocalPath()
	if err != nil {
		return nil, err
	}

	logging.LogInfoByCtxf(ctx, "Set remote '%s' with remote URL '%s' to local Git repository '%s'.", remoteName, remotUrl, localPath)

	return remote, err
}

func (l *LocalGitRepository) SetRemoteUrl(ctx context.Context, remoteUrl string) (err error) {
	remoteUrl = strings.TrimSpace(remoteUrl)
	if len(remoteUrl) <= 0 {
		return tracederrors.TracedError("remoteUrl is empty string")
	}

	name := "origin"

	// TODO: Implement without calling the git binary
	_, err = l.RunGitCommand(ctx, []string{"remote", "set-url", name, remoteUrl})
	if err != nil {
		return err
	}

	path, hostDescription, err := l.GetPathAndHostDescription()
	if err != nil {
		return err
	}

	logging.LogChangedByCtxf(ctx, "Set remote Url for '%v' in git repository '%v' on host '%s' to '%v'.", name, path, hostDescription, remoteUrl)

	return nil
}

func (l *LocalGitRepository) CloneToTemporaryRepository(ctx context.Context) (gitinterfaces.GitRepository, error) {
	return nil, tracederrors.TracedErrorNotImplemented()
}
