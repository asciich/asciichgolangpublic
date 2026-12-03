package httputilsinterfaces

import (
	"context"
	"crypto/x509"
	"net/http"
)

type Response interface {
	CheckStatusCode(expectedStatusCodes []int) error
	GetBodyAsBytes() (body []byte, err error)
	GetBodyAsString() (body string, err error)
	IsStatusCode(expectedStatusCode int) bool
	IsStatusCode200Ok() bool
	SetBody(body []byte) (err error)
	SetStatusCode(statusCode int) (err error)
	RunJqQueryAgainstBody(query string) (result string, err error)
	RunYqQueryAgainstBody(query string) (result string, err error)

	// SetHeaders stores the response headers.
	SetHeaders(headers http.Header) error

	// GetHeader returns the first value of the response header with the given name.
	//
	// The header name is case-insensitive.
	// An error is returned if the header is not present. Use HasHeader to check for optional headers.
	GetHeader(name string) (value string, err error)

	// HasHeader returns true if the response contains a header with the given name.
	//
	// The header name is case-insensitive.
	HasHeader(name string) (hasHeader bool, err error)

	// UnmarshalBodyAsJson unmarshals the JSON body of the response into target.
	//
	// target must be a non nil pointer. An error is returned if the body is not valid JSON.
	UnmarshalBodyAsJson(target any) error

	// GetServerEndEntitiyCertificate returns the server's end entity (leaf) certificate
	GetServerEndEntitiyCertificate(ctx context.Context) (*x509.Certificate, error)

	// GetServerCertificateChain returns the full certificate chain from the server
	GetServerCertificateChain(ctx context.Context) ([]*x509.Certificate, error)

	// LogCertInfo logs the server's certificate information
	LogCertInfo(ctx context.Context) error
}
