# textutils

Functions to modify texts.

This package provides higher level text manipulation.
For lower level functions see [stringsutils](../datatypes/stringsutils/README.md) instead.

## Phone number detection

`ContainsPhoneNumber` checks if a text contains a Swiss phone number (in the common national and international notations) or an international phone number of another European country.

```golang
package main

import (
	"fmt"

	"github.com/asciich/asciichgolangpublic/pkg/textutils"
)

func main() {
	found, err := textutils.ContainsPhoneNumber("Call me on +41 79 111 22 33 tomorrow.")
	if err != nil {
		panic(err)
	}

	fmt.Println(found) // true
}
```

## Examples

- [Example_ContainsPhoneNumber_test.go](Example_ContainsPhoneNumber_test.go)

## Specifications

For specifications see [textutils.spec.md](textutils.spec.md)
