# commandexecutorgit


This is the GitRepository implementation based on a CommandExecutor (e.g. Bash, SSH...).
This means it's a wrapper around the "git" binary which needs to be available.
While very inefficient this solution can manage git repository on remote hosts, inside containers...
which makes it very flexible.

When dealing with locally available repositories it's recommended to use the [`localgitoo`](../localgitoo/README.md) package
which uses go build in git functionality instead.

## Functions

- [`Clone`](clone.go): Clone a repository by URL (or path) into a given output directory using the given command executor.
- [`GetRepositoryRootPathByPath`](reporoot.go): Get the root path of the repository containing a path.
