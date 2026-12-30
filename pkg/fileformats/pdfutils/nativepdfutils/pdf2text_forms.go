package nativepdfutils

import (
	"strings"

	"github.com/ledongthuc/pdf"
)

// maxXObjectDepth limits the nesting of form XObjects which are followed. This protects against cyclic references.
const maxXObjectDepth = 8

// extractXObjectText returns the text of all form XObjects which are drawn (operator 'Do') by the content stream 'content'.
//
// PDFs created by merging tools like gopdf contain the original page inside a form XObject.
// The text extraction of the 'ledongthuc/pdf' library does not follow the 'Do' operator and therefore sees an empty page.
//
// If withOwnText is false only the text of the drawn form XObjects is returned.
// This is used for page content streams whose own text is already extracted by the library.
// If withOwnText is true the text operators of the content stream itself are evaluated as well.
// This is used for the content of the form XObjects.
//
// The function never panics. On unexpected input it returns the text extracted so far.
func extractXObjectText(content pdf.Value, resources pdf.Value, withOwnText bool, depth int) (ret string) {
	if depth > maxXObjectDepth {
		return ""
	}

	if content.Kind() == pdf.Null {
		return ""
	}

	var sb strings.Builder

	// The underlying PDF library may panic on broken input.
	defer func() {
		r := recover()
		if r != nil {
			ret = sb.String()
		}
	}()

	var enc pdf.TextEncoding

	decode := func(raw string) string {
		if enc == nil {
			return raw
		}

		return enc.Decode(raw)
	}

	handler := func(stk *pdf.Stack, op string) {
		if op == "Do" {
			if stk.Len() < 1 {
				return
			}

			name := stk.Pop().Name()

			xobject := resources.Key("XObject").Key(name)
			if xobject.Key("Subtype").Name() != "Form" {
				return
			}

			formResources := xobject.Key("Resources")
			if formResources.Kind() != pdf.Dict {
				formResources = resources
			}

			text := extractXObjectText(xobject, formResources, true, depth+1)
			if text != "" {
				sb.WriteString(text)
				if !strings.HasSuffix(text, "\n") {
					sb.WriteString("\n")
				}
			}

			return
		}

		if !withOwnText {
			return
		}

		switch op {
		case "Tf":
			if stk.Len() < 2 {
				return
			}

			stk.Pop() // font size
			name := stk.Pop().Name()

			font := pdf.Font{V: resources.Key("Font").Key(name)}
			enc = font.Encoder()
		case "Tj":
			if stk.Len() < 1 {
				return
			}

			sb.WriteString(decode(stk.Pop().RawString()))
		case "'", "\"":
			if stk.Len() < 1 {
				return
			}

			sb.WriteString("\n")
			sb.WriteString(decode(stk.Pop().RawString()))
		case "TJ":
			if stk.Len() < 1 {
				return
			}

			array := stk.Pop()
			for i := range array.Len() {
				element := array.Index(i)
				if element.Kind() == pdf.String {
					sb.WriteString(decode(element.RawString()))
				} else if element.Float64() < -200 {
					// Large negative kerning is a word space.
					sb.WriteString(" ")
				}
			}
		case "Td", "TD":
			if stk.Len() < 2 {
				return
			}

			ty := stk.Pop().Float64()
			stk.Pop() // tx

			if ty != 0 {
				sb.WriteString("\n")
			} else {
				sb.WriteString(" ")
			}
		case "T*", "ET":
			sb.WriteString("\n")
		case "Tm":
			sb.WriteString(" ")
		}
	}

	if content.Kind() == pdf.Array {
		for i := range content.Len() {
			pdf.Interpret(content.Index(i), handler)
		}
	} else {
		pdf.Interpret(content, handler)
	}

	return sb.String()
}
