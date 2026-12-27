package nativesynologynasutils

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	requestTimeout = 30 * time.Second

	authApiName = "SYNO.API.Auth"
	authCgi     = "auth.cgi"
)

// Sends the form as POST request to the given endpoint and returns the response body.
//
// The form is sent in the body and not in the URL to keep credentials and session ids out of URLs and logs.
func postForm(ctx context.Context, settings *connectionSettings, endpoint *url.URL, form url.Values) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint.String(), strings.NewReader(form.Encode()))
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to create request for '%s': %w", endpoint.Redacted(), err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := settings.client.Do(req)
	if err != nil {
		var certificateError *tls.CertificateVerificationError
		if errors.As(err, &certificateError) {
			return nil, tracederrors.TracedErrorf(
				"Request to '%s' failed because the TLS certificate of the NAS could not be verified. "+
					"To skip the verification enable the insecure option (CLI flag '--insecure' or environment variable '%s=true'): %w",
				endpoint.Redacted(),
				ENV_VAR_INSECURE,
				err,
			)
		}

		return nil, tracederrors.TracedErrorf("Request to '%s' failed: %w", endpoint.Redacted(), err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, tracederrors.TracedErrorf("Request to '%s' failed with HTTP status '%d'.", endpoint.Redacted(), resp.StatusCode)
	}

	ret, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to read response of '%s': %w", endpoint.Redacted(), err)
	}

	return ret, nil
}

// The result of a call to the Web API which reached the NAS and was understood.
type apiResult[T any] struct {
	// True if the NAS reports the call as successful.
	Success bool

	// The decoded 'data' of the response.
	Data T

	// The error code reported by the NAS. Only set if Success is false.
	ErrorCode int
}

// Returns the URL of the given Web API 'cgi' (e.g. 'entry.cgi').
func getEndpoint(settings *connectionSettings, cgi string) *url.URL {
	return settings.baseUrl.JoinPath("webapi", cgi)
}

// Calls the given Web API 'cgi' (e.g. 'entry.cgi') and decodes the 'data' of the response into T.
//
// An unsuccessful API response is not an error here. It is reported by apiResult.Success and apiResult.ErrorCode.
// An error is only returned if the NAS could not be reached or the response could not be understood.
func callApiRaw[T any](ctx context.Context, settings *connectionSettings, cgi string, form url.Values) (*apiResult[T], error) {
	endpoint := getEndpoint(settings, cgi)

	body, err := postForm(ctx, settings, endpoint, form)
	if err != nil {
		return nil, err
	}

	var response struct {
		Success bool `json:"success"`
		Data    T    `json:"data"`
		Error   *struct {
			Code int `json:"code"`
		} `json:"error"`
	}

	err = json.Unmarshal(body, &response)
	if err != nil {
		return nil, tracederrors.TracedErrorf("Unable to parse response of API '%s' method '%s' of '%s': %w", form.Get("api"), form.Get("method"), endpoint.Redacted(), err)
	}

	ret := &apiResult[T]{
		Success: response.Success,
		Data:    response.Data,
	}

	if !response.Success {
		ret.ErrorCode = errorCodeNotReported
		if response.Error != nil {
			ret.ErrorCode = response.Error.Code
		}
	}

	return ret, nil
}

// Calls the given Web API 'cgi' (e.g. 'entry.cgi') and decodes the 'data' of the response into T.
//
// An unsuccessful API response is returned as error containing the API error code and a readable description.
func callApi[T any](ctx context.Context, settings *connectionSettings, cgi string, form url.Values) (*T, error) {
	result, err := callApiRaw[T](ctx, settings, cgi, form)
	if err != nil {
		return nil, err
	}

	if !result.Success {
		return nil, newApiError(form.Get("api"), form.Get("method"), getEndpoint(settings, cgi), result.ErrorCode)
	}

	return &result.Data, nil
}

// An open session on the NAS.
type loginSession struct {
	// The session type used to log in. The logout must use the same one.
	name string

	// The session id.
	sid string
}

type loginData struct {
	Sid string `json:"sid"`
}

// Returns the session types to try to log in in the order they are tried.
//
// If a session type is set it is the only one. Otherwise all known session types are tried.
func getSessionNamesToTry(settings *connectionSettings) []string {
	if settings.pinnedSession != "" {
		return []string{settings.pinnedSession}
	}

	return getSessionNames()
}

// Sends a single login request using the given session type.
func loginWithSessionName(ctx context.Context, settings *connectionSettings, sessionName string) (*apiResult[loginData], error) {
	form := url.Values{}
	form.Set("api", authApiName)
	form.Set("version", "3")
	form.Set("method", "login")
	form.Set("account", settings.username)
	form.Set("passwd", settings.password)
	form.Set("session", sessionName)
	form.Set("format", "sid")

	return callApiRaw[loginData](ctx, settings, authCgi, form)
}

// Logs in and returns the session.
//
// If no session type is set the session types are tried one after the other.
// The next one is only tried if the NAS rejects the current one with the error code 402 (permission denied).
// Every other error stops immediately, e.g. 400 (wrong password).
func login(ctx context.Context, settings *connectionSettings) (*loginSession, error) {
	sessionNames := getSessionNamesToTry(settings)

	logging.LogInfoByCtxf(ctx, "Login to Synology NAS '%s' started. Session types to try: '%s'.", settings.baseUrl.Redacted(), strings.Join(sessionNames, "', '"))

	for i, sessionName := range sessionNames {
		result, err := loginWithSessionName(ctx, settings, sessionName)
		if err != nil {
			return nil, err
		}

		if result.Success {
			if result.Data.Sid == "" {
				return nil, tracederrors.TracedErrorf("Login to Synology NAS '%s' did not return a session id.", settings.baseUrl.Redacted())
			}

			logging.LogInfoByCtxf(ctx, "Login to Synology NAS '%s' finished using the session type '%s'.", settings.baseUrl.Redacted(), sessionName)

			return &loginSession{name: sessionName, sid: result.Data.Sid}, nil
		}

		if result.ErrorCode != errorCodePermissionDenied {
			return nil, newApiError(authApiName, "login", getEndpoint(settings, authCgi), result.ErrorCode)
		}

		isLast := i == len(sessionNames)-1
		if !isLast {
			logging.LogInfoByCtxf(
				ctx,
				"Login to Synology NAS '%s' using the session type '%s' was rejected with the error code '%d'. Trying the session type '%s'. "+
					"The NAS logs the rejected attempt as failed sign-in. Set the session type ('--session' or '%s') to skip the attempt.",
				settings.baseUrl.Redacted(),
				sessionName,
				result.ErrorCode,
				sessionNames[i+1],
				ENV_VAR_SESSION,
			)
		}
	}

	if len(sessionNames) == 1 {
		return nil, newApiError(authApiName, "login", getEndpoint(settings, authCgi), errorCodePermissionDenied)
	}

	return nil, tracederrors.TracedErrorf(
		"Login to Synology NAS '%s' failed. All session types ('%s') were rejected with the error code '%d': %s",
		settings.baseUrl.Redacted(),
		strings.Join(sessionNames, "', '"),
		errorCodePermissionDenied,
		getErrorCodeDescription(errorCodePermissionDenied),
	)
}

// Closes the session. A failing logout is only logged since the work is already done at this point
// and the session expires on the NAS anyway.
//
// Intended to be used with defer.
func logout(ctx context.Context, settings *connectionSettings, session *loginSession) {
	// Logout must also work if the ctx is already cancelled.
	logoutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), requestTimeout)
	defer cancel()

	form := url.Values{}
	form.Set("api", authApiName)
	form.Set("version", "1")
	form.Set("method", "logout")
	form.Set("session", session.name)
	form.Set("_sid", session.sid)

	_, err := callApi[struct{}](logoutCtx, settings, authCgi, form)
	if err != nil {
		logging.LogInfoByCtxf(ctx, "Logout from Synology NAS '%s' failed. The session expires on its own. Reason: %s", settings.baseUrl.Redacted(), err)
		return
	}

	logging.LogInfoByCtxf(ctx, "Logout from Synology NAS '%s' finished.", settings.baseUrl.Redacted())
}
