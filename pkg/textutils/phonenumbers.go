package textutils

import (
	"regexp"
	"strings"
	"sync"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// foreignCountryCodes contains the country codes (without leading '+' or '00') of all
// supported European countries except Switzerland.
//
// Switzerland (41) is intentionally missing. Swiss numbers are validated with a stricter rule.
// Liechtenstein (423) and the Vatican City (39) are covered as well.
var foreignCountryCodes = []string{
	"7",
	"30", "31", "32", "33", "34", "36", "39", "40", "43", "44", "45", "46", "47", "48", "49",
	"90",
	"350", "351", "352", "353", "354", "355", "356", "357", "358", "359",
	"370", "371", "372", "373", "375", "376", "377", "378",
	"380", "381", "382", "383", "385", "386", "387", "389",
	"420", "421", "423",
}

// phoneNumberPatterns holds all compiled regular expressions used to validate a candidate.
type phoneNumberPatterns struct {
	// Normalized national Swiss number: 0 + 9 digits, first significant digit 2-9.
	swissNational *regexp.Regexp

	// Normalized international Swiss number: +41 or 0041 + 9 digits, first significant digit 2-9.
	swissInternational *regexp.Regexp

	// First group of a Swiss international number. It must contain the complete prefix.
	swissPrefix *regexp.Regexp

	// Normalized international number of any other supported country.
	foreignInternational *regexp.Regexp

	// First group of a foreign international number. It must contain the country code.
	foreignPrefix *regexp.Regexp

	// First group in front of a bracketed trunk zero "(0)". It must be exactly '+<country code>' or '00<country code>'.
	trunkZeroPrefix *regexp.Regexp
}

// Compiled only once and only when needed.
var getPhoneNumberPatterns = sync.OnceValues(compilePhoneNumberPatterns)

func compilePhoneNumberPatterns() (*phoneNumberPatterns, error) {
	countryCodes := strings.Join(foreignCountryCodes, "|")

	ret := &phoneNumberPatterns{}

	toCompile := []struct {
		target **regexp.Regexp
		expr   string
	}{
		{&ret.swissNational, `^0[2-9][0-9]{8}$`},
		{&ret.swissInternational, `^(?:\+41|0041)[2-9][0-9]{8}$`},
		{&ret.swissPrefix, `^(?:\+41|0041)[0-9]*$`},
		{&ret.foreignInternational, `^(?:\+|00)(?:` + countryCodes + `)[0-9]{4,12}$`},
		{&ret.foreignPrefix, `^(?:\+|00)(?:` + countryCodes + `)[0-9]*$`},
		{&ret.trunkZeroPrefix, `^(?:\+|00)(?:41|` + countryCodes + `)$`},
	}

	for _, item := range toCompile {
		var err error
		*item.target, err = regexp.Compile(item.expr)
		if err != nil {
			return nil, tracederrors.TracedErrorf("Compile phone number pattern '%s' failed: %w", item.expr, err)
		}
	}

	return ret, nil
}

// phoneNumberUnit is a single part of a phone number candidate:
//   - a group of digits like "079" or "+41" (the leading '+' is kept in the text)
//   - a group of digits in brackets like "(079)" or "(0)" (brackets are not part of the text)
type phoneNumberUnit struct {
	text      string
	bracketed bool
}

func isAsciiDigit(r rune) bool {
	return r >= '0' && r <= '9'
}

func isPhoneNumberSeparator(r rune) bool {
	switch r {
	case ' ', '\u00a0', '-', '.', '/':
		return true
	}

	return false
}

// readPhoneNumberUnit reads one unit starting at the position 'start'.
//
// Bracketed units are restricted:
//   - The first unit of a candidate may be bracketed if it has at least 2 digits, e.g. "(079)".
//   - Every other unit may only be bracketed if it is the trunk zero "(0)".
func readPhoneNumberUnit(runes []rune, start int, isFirst bool) (phoneNumberUnit, int, bool) {
	if start >= len(runes) {
		return phoneNumberUnit{}, start, false
	}

	if isAsciiDigit(runes[start]) {
		end := start
		for end < len(runes) && isAsciiDigit(runes[end]) {
			end++
		}

		return phoneNumberUnit{text: string(runes[start:end])}, end, true
	}

	if runes[start] == '(' {
		end := start + 1
		for end < len(runes) && isAsciiDigit(runes[end]) {
			end++
		}

		if end == start+1 || end >= len(runes) || runes[end] != ')' {
			return phoneNumberUnit{}, start, false
		}

		content := string(runes[start+1 : end])

		if isFirst && len(content) < 2 {
			return phoneNumberUnit{}, start, false
		}

		if !isFirst && content != "0" {
			return phoneNumberUnit{}, start, false
		}

		return phoneNumberUnit{text: content, bracketed: true}, end + 1, true
	}

	return phoneNumberUnit{}, start, false
}

// isPhoneNumberRunStart returns true if a candidate may start at position 'pos'.
// A candidate never starts directly behind a digit.
func isPhoneNumberRunStart(runes []rune, pos int) bool {
	r := runes[pos]

	if isAsciiDigit(r) {
		return true
	}

	if pos > 0 && isAsciiDigit(runes[pos-1]) {
		return false
	}

	if r == '+' {
		return pos+1 < len(runes) && isAsciiDigit(runes[pos+1])
	}

	if r == '(' {
		_, _, ok := readPhoneNumberUnit(runes, pos, true)
		return ok
	}

	return false
}

// scanPhoneNumberRun reads the maximal candidate starting at 'start'.
// Units are joined by none or exactly one separator. A separator is only consumed
// if it is directly followed by another unit.
//
// It returns the units and the position behind the last consumed rune.
func scanPhoneNumberRun(runes []rune, start int) ([]phoneNumberUnit, int) {
	ret := []phoneNumberUnit{}

	pos := start
	hasPlus := false
	if runes[pos] == '+' {
		hasPlus = true
		pos++
	}

	for pos < len(runes) {
		unit, next, ok := readPhoneNumberUnit(runes, pos, len(ret) == 0)
		if !ok {
			break
		}

		if len(ret) == 0 && hasPlus {
			unit.text = "+" + unit.text
		}

		ret = append(ret, unit)
		pos = next

		if pos < len(runes) && isPhoneNumberSeparator(runes[pos]) {
			_, _, ok := readPhoneNumberUnit(runes, pos+1, false)
			if !ok {
				break
			}

			pos++
		}
	}

	return ret, pos
}

// isValidPhoneNumber validates the complete candidate. Partial matches are not accepted.
func isValidPhoneNumber(patterns *phoneNumberPatterns, units []phoneNumberUnit) bool {
	if len(units) == 0 {
		return false
	}

	first := units[0]
	if first.bracketed && len(first.text) < 2 {
		return false
	}

	// Normalize: concatenate all digits. A trunk zero "(0)" is dropped but only directly behind the country code.
	var normalized strings.Builder
	for i, unit := range units {
		if unit.bracketed && i > 0 {
			if i != 1 || first.bracketed || !patterns.trunkZeroPrefix.MatchString(first.text) {
				return false
			}

			continue
		}

		normalized.WriteString(unit.text)
	}

	number := normalized.String()

	switch {
	case patterns.swissNational.MatchString(number):
		return true
	case patterns.swissInternational.MatchString(number):
		// The country code must not be split by a separator, e.g. "00 41 79 ..." is invalid.
		return patterns.swissPrefix.MatchString(first.text)
	case patterns.foreignInternational.MatchString(number):
		return patterns.foreignPrefix.MatchString(first.text)
	}

	return false
}

// ContainsPhoneNumber returns true if toCheck contains a Swiss phone number or an
// international phone number of another European country.
//
// Invalid input is never an error. An empty string or a string without a phone number returns false.
// An error is only returned if the check itself can not be performed.
//
// For the supported notations and the matching rules see textutils.spec.md.
func ContainsPhoneNumber(toCheck string) (bool, error) {
	patterns, err := getPhoneNumberPatterns()
	if err != nil {
		return false, err
	}

	runes := []rune(toCheck)

	for pos := 0; pos < len(runes); {
		if !isPhoneNumberRunStart(runes, pos) {
			pos++
			continue
		}

		units, end := scanPhoneNumberRun(runes, pos)
		if isValidPhoneNumber(patterns, units) {
			return true, nil
		}

		pos = max(end, pos+1)
	}

	return false, nil
}
