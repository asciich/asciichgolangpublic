// Package chatbotgeneric provides small generic helpers for chatbot packages.
//
// See chatbotgeneric.spec.md for the specification.
package chatbotgeneric

import "strings"

// MatchRelaxed implements the relaxed match strictness.
//
// The message and every expected value are stripped (leading and trailing
// whitespace removed) and compared ignoring case. It returns true if the
// message matches at least one of the expected values and false if no
// expected value is given. The whole message must match.
func MatchRelaxed(message string, expected ...string) bool {
	normalizedMessage := strings.TrimSpace(message)

	for _, e := range expected {
		if strings.EqualFold(normalizedMessage, strings.TrimSpace(e)) {
			return true
		}
	}

	return false
}
