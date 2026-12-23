package testcase

import (
	"context"
	"fmt"
	"slices"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/commandexecutor/commandexecutorinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpcommandexecutorclientoo"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpgeneric"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpnativeclientoo"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httpoptions"
	"github.com/asciich/asciichgolangpublic/pkg/httputils/httputilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testresults"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testutilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

type TestCaseExecutorHttpRequest struct {
	TestCaseExecutorBase
}

func (t *TestCaseExecutorHttpRequest) GetName() (string, error) {
	return "http_request", nil
}

// Returns the HTTP client to use:
// The native client on localhost, otherwise the client using the command executor.
func getHttpClient(commandExecutor commandexecutorinterfaces.CommandExecutor) (httputilsinterfaces.Client, error) {
	isLocalhost, err := commandExecutor.IsRunningOnLocalhost()
	if err != nil {
		return nil, err
	}

	if isLocalhost {
		return httpnativeclientoo.NewNativeClient(), nil
	}

	return httpcommandexecutorclientoo.NewClient(commandExecutor)
}

// Sends the request and returns the status code of the response.
//
// A status code which is not accepted by the HTTP client itself (e.g. 404) is not an error here.
// An error is only returned if no response was received at all (e.g. connection refused).
func sendRequestAndGetStatusCode(ctx context.Context, client httputilsinterfaces.Client, url string, method string) (int, error) {
	response, err := client.SendRequest(
		ctx,
		&httpoptions.RequestOptions{
			Url:    url,
			Method: method,
		},
	)

	if response == nil {
		if err == nil {
			err = tracederrors.TracedError("No response received.")
		}

		return 0, err
	}

	if err != nil && !httpgeneric.IsErrorUnexpectedStatusCode(err) {
		return 0, err
	}

	return response.GetStatusCode()
}

func (t *TestCaseExecutorHttpRequest) setFailed(result *testresults.TestCaseResult, baseMessage string) error {
	failedMessage, err := t.FormatFailedMessage(baseMessage)
	if err != nil {
		return err
	}

	return result.SetFailedMessage(failedMessage)
}

func (t *TestCaseExecutorHttpRequest) Run(ctx context.Context, commandExecutor commandexecutorinterfaces.CommandExecutor) (testutilsinterfaces.TestResult, error) {
	tStart := time.Now()

	name, err := t.GetTestCaseName()
	if err != nil {
		return nil, err
	}

	result := &testresults.TestCaseResult{
		Name: name,
	}

	if commandExecutor == nil {
		return nil, tracederrors.TracedErrorNil("commandExecutor")
	}

	url, err := t.GetUrl()
	if err != nil {
		return nil, err
	}

	err = urlsutils.CheckIsUrl(url)
	if err != nil {
		return nil, err
	}

	method, err := t.GetMethod()
	if err != nil {
		return nil, err
	}

	allowedStatusCodes, err := t.GetAllowedExitCodes()
	if err != nil {
		return nil, err
	}

	client, err := getHttpClient(commandExecutor)
	if err != nil {
		return nil, err
	}

	statusCode, requestErr := sendRequestAndGetStatusCode(ctx, client, url, method)

	tEnd := time.Now()

	if requestErr != nil {
		err = t.setFailed(
			result,
			fmt.Sprintf("The HTTP '%s' request to '%s' failed: %v", method, url, requestErr),
		)
		if err != nil {
			return nil, err
		}
	} else if slices.Contains(allowedStatusCodes, statusCode) {
		err = result.SetSuccessMessage(
			fmt.Sprintf("The HTTP '%s' request to '%s' returned the allowed status code '%d'.", method, url, statusCode),
		)
		if err != nil {
			return nil, err
		}
	} else {
		err = t.setFailed(
			result,
			fmt.Sprintf("The HTTP '%s' request to '%s' returned the status code '%d' which is not in the allowed status codes %v.", method, url, statusCode, allowedStatusCodes),
		)
		if err != nil {
			return nil, err
		}
	}

	err = result.SetTimeStart(&tStart)
	if err != nil {
		return nil, err
	}

	err = result.SetTimeEnd(&tEnd)
	if err != nil {
		return nil, err
	}

	return result, nil
}
