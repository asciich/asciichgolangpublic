# urlsutils

Helpers to work with URLs.

## ParseUrl

`ParseUrl` parses a string as URL and fills in missing parts with configurable defaults for scheme, hostname and port.
Explicit values in the input are never overridden.

```golang
package main

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

func main() {
	u, err := urlsutils.ParseUrl(context.Background(), "/api/v1", &urlsoptions.ParseOptions{
		DefaultScheme: "https",
		DefaultHost:   "localhost",
		DefaultPort:   8443,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(u.String()) // https://localhost:8443/api/v1
}
```

## ParseUrlAsString

`ParseUrlAsString` performs the `ParseUrl` but additionally returns the URL directly as string.

```golang
package main

import (
	"context"
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils/urlsoptions"
)

func main() {
	s, err := urlsutils.ParseUrlAsString(context.Background(), "/api/v1", &urlsoptions.ParseOptions{
		DefaultScheme: "https",
		DefaultHost:   "localhost",
		DefaultPort:   8443,
	})
	if err != nil {
		panic(err)
	}

	fmt.Println(s) // https://localhost:8443/api/v1
}
```

## Examples

- [Example_ParseUrl_test.go](Example_ParseUrl_test.go)
- [Example_ParseUrlAsString_test.go](Example_ParseUrlAsString_test.go)

## Specifications

For specifications see [urlsutils.spec.md](urlsutils.spec.md)
