package testcase

import (
	"context"
	"net/url"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/storage/s3/nativeminioclient"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testresults"
	"github.com/asciich/asciichgolangpublic/pkg/testutils/testutilsinterfaces"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

// Returns the S3 endpoint as set in the test case.
func (t *TestCase) GetEndpoint() (string, error) {
	if t.Endpoint == "" {
		return "", tracederrors.TracedError("endpoint not set")
	}

	return t.Endpoint, nil
}

// Returns the S3 bucket name.
func (t *TestCase) GetBucket() (string, error) {
	if t.Bucket == "" {
		return "", tracederrors.TracedError("bucket not set")
	}

	return t.Bucket, nil
}

// Returns the S3 object key.
func (t *TestCase) GetObjectKey() (string, error) {
	if t.ObjectKey == "" {
		return "", tracederrors.TracedError("object_key not set")
	}

	return t.ObjectKey, nil
}

func (t *TestCaseExecutorBase) GetEndpoint() (string, error) {
	testCase, err := t.GetDataAsTestCase()
	if err != nil {
		return "", err
	}

	return testCase.GetEndpoint()
}

func (t *TestCaseExecutorBase) GetBucket() (string, error) {
	testCase, err := t.GetDataAsTestCase()
	if err != nil {
		return "", err
	}

	return testCase.GetBucket()
}

func (t *TestCaseExecutorBase) GetObjectKey() (string, error) {
	testCase, err := t.GetDataAsTestCase()
	if err != nil {
		return "", err
	}

	return testCase.GetObjectKey()
}

// Returns the parsed S3 endpoint URL.
// A missing scheme defaults to https.
//
// Use url.URL.Redacted() for log and result messages since the URL may contain userinfo.
func (t *TestCaseExecutorBase) getS3EndpointUrl(ctx context.Context) (*url.URL, error) {
	endpoint, err := t.GetEndpoint()
	if err != nil {
		return nil, err
	}

	return urlsutils.ParseUrl(ctx, endpoint, nativeminioclient.GetUrlParseOptions())
}

// Sets the success or the failed message, the start and end time and returns the result.
func (t *TestCaseExecutorBase) finishResult(result *testresults.TestCaseResult, tStart time.Time, passed bool, successMessage string, failedBaseMessage string) (testutilsinterfaces.TestResult, error) {
	if result == nil {
		return nil, tracederrors.TracedErrorNil("result")
	}

	tEnd := time.Now()

	if passed {
		err := result.SetSuccessMessage(successMessage)
		if err != nil {
			return nil, err
		}
	} else {
		failedMessage, err := t.FormatFailedMessage(failedBaseMessage)
		if err != nil {
			return nil, err
		}

		err = result.SetFailedMessage(failedMessage)
		if err != nil {
			return nil, err
		}
	}

	err := result.SetTimeStart(&tStart)
	if err != nil {
		return nil, err
	}

	err = result.SetTimeEnd(&tEnd)
	if err != nil {
		return nil, err
	}

	return result, nil
}
