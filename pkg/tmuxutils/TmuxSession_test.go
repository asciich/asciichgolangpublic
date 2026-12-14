package tmuxutils_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/contextutils"
	"github.com/asciich/asciichgolangpublic/pkg/testutils"
	"github.com/asciich/asciichgolangpublic/pkg/tmuxutils"
)

func getCtx() context.Context {
	return contextutils.ContextVerbose()
}

func TestTemuxSession_CreateAndDeleteSession(t *testing.T) {
	testutils.SkipIfRunningInGithub(t)

	tests := []struct {
		testmessage string
	}{
		{"testcase"},
	}

	for _, tt := range tests {
		t.Run(
			testutils.MustFormatAsTestname(tt),
			func(t *testing.T) {
				ctx := getCtx()

				tmux, err := tmuxutils.GetTmuxOnLocalMachine()
				require.NoError(t, err)

				session, err := tmux.GetSessionByName("sessionName")
				require.NoError(t, err)
				defer session.Delete(ctx)

				for range 2 {
					err := session.Delete(ctx)
					require.NoError(t, err)

					exists, err := session.Exists(ctx)
					require.NoError(t, err)
					require.False(t, exists)
				}

				for range 2 {
					err := session.Create(ctx)
					require.NoError(t, err)

					exists, err := session.Exists(ctx)
					require.NoError(t, err)
					require.True(t, exists)
				}

				time.Sleep(1 * time.Second)

				for range 2 {
					err := session.Delete(ctx)
					require.NoError(t, err)

					exists, err := session.Exists(ctx)
					require.NoError(t, err)
					require.False(t, exists)
				}
			},
		)
	}
}
