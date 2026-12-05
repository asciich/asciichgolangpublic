package urlsutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

// This example shows how ParseUrl fills in missing scheme, hostname and port
// and how explicit values of the input are kept.
func ExampleParseUrl() {
	ctx := context.Background()

	options := &urlsoptions.ParseOptions{
		DefaultScheme: "http",
		DefaultHost:   "localhost",
		DefaultPort:   8080,
	}

	// Everything is missing: all defaults are used.
	u, err := urlsutils.ParseUrl(ctx, "", options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(u.String())

	// Only a path is given: scheme, host and port are added.
	u, err = urlsutils.ParseUrl(ctx, "/api/v1", options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(u.String())

	// An explicit port is never overridden.
	u, err = urlsutils.ParseUrl(ctx, "example.com:3000/health", options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(u.String())

	// An explicit scheme is never overridden, the missing port is added.
	u, err = urlsutils.ParseUrl(ctx, "https://example.com", options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(u.String())

	// Output:
	// http://localhost:8080
	// http://localhost:8080/api/v1
	// http://example.com:3000/health
	// https://example.com:8080
}
