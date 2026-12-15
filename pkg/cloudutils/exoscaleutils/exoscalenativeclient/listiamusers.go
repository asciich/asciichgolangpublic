package exoscalenativeclient

import (
	"context"
	"sort"

	v3 "github.com/exoscale/egoscale/v3"
	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

func ListIamUserNames(ctx context.Context, client *v3.Client) ([]string, error) {
	logging.LogInfoByCtxf(ctx, "List exoscale IAM user names started.")

	if client == nil {
		return nil, tracederrors.TracedErrorNil("client")
	}

	resp, err := client.ListUsers(ctx)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Failed to list exoscale IAM users: %w", err)
	}

	userNames := []string{}
	for _, u := range resp.Users {
		userNames = append(userNames, u.Email)
	}

	sort.Strings(userNames)

	logging.LogInfoByCtxf(ctx, "List exoscale IAM user names finished. Found %d users.", len(userNames))

	return userNames, nil
}
