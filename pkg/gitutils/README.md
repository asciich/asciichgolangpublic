# gitutils package

Utilities for working with Git repositories, branches, commits, and tags.

## Subpackages

* [commandexecutorgit](./commandexecutorgit/README.md): Git operations using command executor and git shell commands (works remotely via SSH).
* [commandexecutorgitoo](./commandexecutorgitoo/README.md): Object-oriented wrapper around commandexecutorgit.
* [gitgeneric](./gitgeneric/README.md): Generic Git utilities (pure in-memory operations).
* [gitinterfaces](./gitinterfaces/README.md): Git interfaces.
* [localgitoo](./localgitoo/README.md): Legacy object-oriented implementation of a locally available git repository (local only).
* [gitlabutils](./gitlabutils/README.md): GitLab-specific utilities.
* [nativegit](./nativegit/README.md): Native Git operations using Go libraries (local only).
* [nativegitoo](./nativegitoo/README.md): Object-oriented wrapper around nativegit.
* [precommitutils](./precommitutils/README.md): Utilities for pre-commit config files.

## Implementation Pattern

This package follows the dual-implementation pattern described in [AGENTS.md](/AGENTS.md):
- [`nativegit`](nativegit/README.md): Uses native Go git libraries for local execution
- [`commandexecutorgit`](commandexecutorgit/README.md): Uses git shell commands for remote execution

## Examples

* [Example_Clone_test.go](Example_Clone_test.go): Clone a repository (e.g. hosted on github) by its URL into a given output directory using `Clone`.

## Specifications

For specifications see [gitutils.spec.md](gitutils.spec.md)
