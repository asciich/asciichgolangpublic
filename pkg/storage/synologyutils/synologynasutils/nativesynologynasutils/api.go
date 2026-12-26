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

const requestTimeout = 30 * time.Second

// Name of the session used to log in.
//
// The DSM desktop session 'Core' is rejected with the API error code 402 (permission denied)
// for accounts which are not in the administrators group.
// The session 'FileStation' also works for such accounts, so a dedicated non-admin user can be used.
const sessionName = "FileStation"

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

// Calls the given Web API 'cgi' (e.g. 'entry.cgi') and decodes the 'data' of the response into T.
//
// An unsuccessful API response is returned as error containing the API error code.
func callApi[T any](ctx context.Context, settings *connectionSettings, cgi string, form url.Values) (*T, error) {
	endpoint := settings.baseUrl.JoinPath("webapi", cgi)
	apiName := form.Get("api")
	method := form.Get("method")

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
		return nil, tracederrors.TracedErrorf("Unable to parse response of API '%s' method '%s' of '%s': %w", apiName, method, endpoint.Redacted(), err)
	}

	if !response.Success {
		code := -1
		if response.Error != nil {
			code = response.Error.Code
		}

		return nil, tracederrors.TracedErrorf("API '%s' method '%s' of '%s' failed with error code '%d'.", apiName, method, endpoint.Redacted(), code)
	}

	return &response.Data, nil
}

// Logs in and returns the session id.
func login(ctx context.Context, settings *connectionSettings) (string, error) {
	logging.LogInfoByCtxf(ctx, "Login to Synology NAS '%s' started.", settings.baseUrl.Redacted())

	form := url.Values{}
	form.Set("api", "SYNO.API.Auth")
	form.Set("version", "3")
	form.Set("method", "login")
	form.Set("account", settings.username)
	form.Set("passwd", settings.password)
	form.Set("session", sessionName)
	form.Set("format", "sid")

	data, err := callApi[struct {
		Sid string `json:"sid"`
	}](ctx, settings, "auth.cgi", form)
	if err != nil {
		return "", err
	}

	if data.Sid == "" {
		return "", tracederrors.TracedErrorf("Login to Synology NAS '%s' did not return a session id.", settings.baseUrl.Redacted())
	}

	logging.LogInfoByCtxf(ctx, "Login to Synology NAS '%s' finished.", settings.baseUrl.Redacted())

	return data.Sid, nil
}

// Closes the session. A failing logout is only logged since the work is already done at this point
// and the session expires on the NAS anyway.
//
// Intended to be used with defer.
func logout(ctx context.Context, settings *connectionSettings, sid string) {
	// Logout must also work if the ctx is already cancelled.
	logoutCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), requestTimeout)
	defer cancel()

	form := url.Values{}
	form.Set("api", "SYNO.API.Auth")
	form.Set("version", "1")
	form.Set("method", "logout")
	form.Set("session", sessionName)
	form.Set("_sid", sid)

	_, err := callApi[struct{}](logoutCtx, settings, "auth.cgi", form)
	if err != nil {
		logging.LogInfoByCtxf(ctx, "Logout from Synology NAS '%s' failed. The session expires on its own. Reason: %s", settings.baseUrl.Redacted(), err)
		return
	}

	logging.LogInfoByCtxf(ctx, "Logout from Synology NAS '%s' finished.", settings.baseUrl.Redacted())
}
