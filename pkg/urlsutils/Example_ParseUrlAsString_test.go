package urlsutils_test

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

// This example shows how ParseUrlAsString returns the URL with all defaults applied directly as string.
// This is handy if the URL is only passed on, e.g. to an HTTP client or written to a configuration file.
func ExampleParseUrlAsString() {
	ctx := context.Background()

	options := &urlsoptions.ParseOptions{
		DefaultScheme: "https",
		DefaultHost:   "localhost",
		DefaultPort:   8443,
	}

	// Everything is missing: all defaults are used.
	s, err := urlsutils.ParseUrlAsString(ctx, "", options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(s)

	// Only a path is given: scheme, host and port are added.
	s, err = urlsutils.ParseUrlAsString(ctx, "/api/v1", options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(s)

	// An explicit scheme and port are never overridden.
	s, err = urlsutils.ParseUrlAsString(ctx, "http://example.com:3000/health", options)
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(s)

	// Output:
	// https://localhost:8443
	// https://localhost:8443/api/v1
	// http://example.com:3000/health
}
