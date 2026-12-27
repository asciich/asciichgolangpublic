package nativesynologynasutils

import (
	"net/url"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	// Used if the response of the NAS is unsuccessful but contains no error code.
	errorCodeNotReported = -1

	// Permission denied.
	// For the login this means the account is not allowed to use the requested session type.
	errorCodePermissionDenied = 402
)

// Returns a readable description for the error code of the DSM Web API.
func getErrorCodeDescription(code int) string {
	switch code {
	case errorCodeNotReported:
		return "The NAS did not report an error code."
	case 100:
		return "Unknown error."
	case 101:
		return "Invalid parameters. The API, method or version is missing."
	case 102:
		return "The requested API does not exist."
	case 103:
		return "The requested method does not exist."
	case 104:
		return "The requested version does not support the functionality."
	case 105:
		return "The account has no permission for this API. The API may require an administrator account."
	case 106:
		return "The session timed out."
	case 107:
		return "The session was interrupted by a duplicate login."
	case 119:
		return "Invalid session. The session id is unknown or expired."
	case 150:
		return "The request source IP does not match the IP of the login."
	case 400:
		return "No such account or incorrect password."
	case 401:
		return "The account is disabled."
	case errorCodePermissionDenied:
		return "Permission denied. The account may not be allowed to log in with this session type " +
			"(administrators use 'Core', other accounts 'FileStation'), or DSM denies the account or the source IP."
	case 403:
		return "A 2-step verification code is required."
	case 404:
		return "The 2-step verification code could not be authenticated."
	case 406:
		return "2-step verification is enforced for this account. A verification code is required."
	case 407:
		return "The source IP is blocked."
	case 408:
		return "The password is expired and can not be changed."
	case 409:
		return "The password is expired."
	case 410:
		return "The password must be changed."
	default:
		return "Unknown error code. See the Synology DSM Web API documentation for its meaning."
	}
}

// Returns the error for an unsuccessful API call. It contains the error code and a readable description.
func newApiError(apiName string, method string, endpoint *url.URL, code int) error {
	return tracederrors.TracedErrorf(
		"API '%s' method '%s' of '%s' failed with error code '%d': %s",
		apiName,
		method,
		endpoint.Redacted(),
		code,
		getErrorCodeDescription(code),
	)
}
