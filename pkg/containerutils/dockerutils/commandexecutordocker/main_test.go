package commandexecutordocker_test

import (
	"fmt"
	"os"
	"testing"

	"github.com/asciich/asciichgolangpublic/pkg/containerutils/dockerutils/commandexecutordocker"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
)

// TestMain ensures the image used by the tests and examples is present before any of them runs.
//
// "docker pull" streams its progress to stdout. Examples with an "// Output:" comment compare the stdout,
// so a pull during the example would make it fail on a fresh machine (e.g. a new CI runner).
func TestMain(m *testing.M) {
	ctx := contextutils.ContextVerbose()

	docker, err := commandexecutordocker.GetLocalCommandExecutorDocker()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to get local docker: %v\n", err)
		os.Exit(1)
	}

	_, err = docker.PullImage(ctx, "alpine:latest")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to pull image 'alpine:latest': %v\n", err)
		os.Exit(1)
	}

	os.Exit(m.Run())
}
