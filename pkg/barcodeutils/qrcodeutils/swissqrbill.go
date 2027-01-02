package qrcodeutils

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	SwissQRBillCurrencyCHF = "CHF"
	SwissQRBillCurrencyEUR = "EUR"

	SwissQRBillReferenceTypeQRR  = "QRR"
	SwissQRBillReferenceTypeSCOR = "SCOR"
	SwissQRBillReferenceTypeNON  = "NON"
)

var swissQRBillCountryRegex = regexp.MustCompile(`^[A-Z]{2}$`)

// SwissQRBillAddress is a structured address (address type 'S') of the Swiss QR-bill.
type SwissQRBillAddress struct {
	Name        string // required, max 70 characters
	Street      string // optional, max 70 characters
	HouseNumber string // optional, max 16 characters
	PostalCode  string // required, max 16 characters
	Town        string // required, max 35 characters
	Country     string // required, ISO 3166-1 alpha-2 (e.g. 'CH')
}

// SwissQRBill contains the data of a Swiss QR-bill payment part (Swiss Implementation Guidelines QR-bill version 2.x).
type SwissQRBill struct {
	// IBAN or QR-IBAN of the creditor. Must start with 'CH' or 'LI'. Spaces are ignored.
	IBAN string

	Creditor SwissQRBillAddress

	// Amount of the payment. 0 means the amount is open and filled in by the debtor.
	Amount float64

	// Currency is 'CHF' or 'EUR'. Defaults to 'CHF' if empty.
	Currency string

	// Debtor is optional. If nil the debtor is left open.
	Debtor *SwissQRBillAddress

	// ReferenceType is 'QRR' (requires a QR-IBAN), 'SCOR' or 'NON'. Defaults to 'NON' if empty.
	ReferenceType string

	// Reference is the QR reference (27 digits) for 'QRR', the creditor reference ('RF...') for 'SCOR'
	// and must be empty for 'NON'. Spaces are ignored.
	Reference string

	// AdditionalInformation is the unstructured message, max 140 characters.
	AdditionalInformation string
}

// Calculates the ISO 7064 mod 97-10 remainder of a string containing digits and upper case letters.
func mod97(s string) (int, error) {
	rem := 0
	for _, r := range s {
		switch {
		case r >= '0' && r <= '9':
			rem = (rem*10 + int(r-'0')) % 97
		case r >= 'A' && r <= 'Z':
			rem = (rem*100 + int(r-'A') + 10) % 97
		default:
			return 0, tracederrors.TracedErrorf("Invalid character '%c' in '%s'.", r, s)
		}
	}

	return rem, nil
}

func removeSpacesAndUpper(s string) string {
	return strings.ToUpper(strings.ReplaceAll(s, " ", ""))
}

func normalizeSwissIban(iban string) (string, error) {
	if iban == "" {
		return "", tracederrors.TracedErrorEmptyString("iban")
	}

	ret := removeSpacesAndUpper(iban)

	if len(ret) != 21 {
		return "", tracederrors.TracedErrorf("Invalid IBAN '%s': Swiss and Liechtenstein IBANs have 21 characters.", iban)
	}

	if !strings.HasPrefix(ret, "CH") && !strings.HasPrefix(ret, "LI") {
		return "", tracederrors.TracedErrorf("Invalid IBAN '%s': Must start with 'CH' or 'LI'.", iban)
	}

	rem, err := mod97(ret[4:] + ret[:4])
	if err != nil {
		return "", tracederrors.TracedErrorf("Invalid IBAN '%s': %w", iban, err)
	}

	if rem != 1 {
		return "", tracederrors.TracedErrorf("Invalid IBAN '%s': Checksum mismatch.", iban)
	}

	return ret, nil
}

// QR-IBANs have an institution identification (IID) between 30000 and 31999.
func isQrIban(iban string) bool {
	iid, err := strconv.Atoi(iban[4:9])
	if err != nil {
		return false
	}

	return iid >= 30000 && iid <= 31999
}

func isValidQrReference(ref string) bool {
	if len(ref) != 27 {
		return false
	}

	table := [10]int{0, 9, 4, 6, 8, 2, 7, 1, 3, 5}

	carry := 0
	for _, r := range ref[:26] {
		if r < '0' || r > '9' {
			return false
		}
		carry = table[(carry+int(r-'0'))%10]
	}

	last := ref[26]
	if last < '0' || last > '9' {
		return false
	}

	return (10-carry)%10 == int(last-'0')
}

func isValidCreditorReference(ref string) bool {
	if len(ref) < 5 || len(ref) > 25 || !strings.HasPrefix(ref, "RF") {
		return false
	}

	rem, err := mod97(ref[4:] + ref[:4])
	if err != nil {
		return false
	}

	return rem == 1
}

func checkSwissQRBillAddress(role string, address *SwissQRBillAddress) error {
	fields := []struct {
		name     string
		value    string
		max      int
		required bool
	}{
		{"name", address.Name, 70, true},
		{"street", address.Street, 70, false},
		{"house number", address.HouseNumber, 16, false},
		{"postal code", address.PostalCode, 16, true},
		{"town", address.Town, 35, true},
	}

	for _, f := range fields {
		if f.required && f.value == "" {
			return tracederrors.TracedErrorf("The %s %s must not be empty.", role, f.name)
		}

		if utf8.RuneCountInString(f.value) > f.max {
			return tracederrors.TracedErrorf("The %s %s '%s' is longer than %d characters.", role, f.name, f.value, f.max)
		}

		if strings.ContainsAny(f.value, "\r\n") {
			return tracederrors.TracedErrorf("The %s %s must not contain line breaks.", role, f.name)
		}
	}

	if !swissQRBillCountryRegex.MatchString(address.Country) {
		return tracederrors.TracedErrorf("The %s country '%s' must be a two letter upper case ISO 3166-1 code like 'CH'.", role, address.Country)
	}

	return nil
}

func swissQRBillAddressLines(address *SwissQRBillAddress) []string {
	if address == nil {
		return make([]string, 7)
	}

	return []string{"S", address.Name, address.Street, address.HouseNumber, address.PostalCode, address.Town, address.Country}
}

func swissQRBillPayload(bill *SwissQRBill) (string, error) {
	if bill == nil {
		return "", tracederrors.TracedErrorNil("bill")
	}

	iban, err := normalizeSwissIban(bill.IBAN)
	if err != nil {
		return "", err
	}

	err = checkSwissQRBillAddress("creditor", &bill.Creditor)
	if err != nil {
		return "", err
	}

	if bill.Debtor != nil {
		err = checkSwissQRBillAddress("debtor", bill.Debtor)
		if err != nil {
			return "", err
		}
	}

	currency := bill.Currency
	if currency == "" {
		currency = SwissQRBillCurrencyCHF
	}
	if currency != SwissQRBillCurrencyCHF && currency != SwissQRBillCurrencyEUR {
		return "", tracederrors.TracedErrorf("Unsupported currency '%s'. Supported are '%s' and '%s'.", currency, SwissQRBillCurrencyCHF, SwissQRBillCurrencyEUR)
	}

	if math.IsNaN(bill.Amount) || bill.Amount < 0 || bill.Amount > 999999999.99 {
		return "", tracederrors.TracedErrorf("Invalid amount '%v'. Must be between 0 and 999999999.99.", bill.Amount)
	}

	amount := ""
	if bill.Amount > 0 {
		amount = fmt.Sprintf("%.2f", bill.Amount)
	}

	refType := bill.ReferenceType
	if refType == "" {
		refType = SwissQRBillReferenceTypeNON
	}

	reference := removeSpacesAndUpper(bill.Reference)
	qrIban := isQrIban(iban)

	switch refType {
	case SwissQRBillReferenceTypeQRR:
		if !qrIban {
			return "", tracederrors.TracedErrorf("The reference type '%s' requires a QR-IBAN.", refType)
		}
		if !isValidQrReference(reference) {
			return "", tracederrors.TracedErrorf("Invalid QR reference '%s'. Must be 27 digits with a valid checksum.", bill.Reference)
		}
	case SwissQRBillReferenceTypeSCOR:
		if qrIban {
			return "", tracederrors.TracedErrorf("The reference type '%s' requires a regular IBAN but a QR-IBAN was given.", refType)
		}
		if !isValidCreditorReference(reference) {
			return "", tracederrors.TracedErrorf("Invalid creditor reference '%s'. Must be a valid ISO 11649 reference like 'RF18539007547034'.", bill.Reference)
		}
	case SwissQRBillReferenceTypeNON:
		if qrIban {
			return "", tracederrors.TracedErrorf("The reference type '%s' requires a regular IBAN but a QR-IBAN was given.", refType)
		}
		if reference != "" {
			return "", tracederrors.TracedErrorf("The reference type '%s' does not allow a reference.", refType)
		}
	default:
		return "", tracederrors.TracedErrorf("Unsupported reference type '%s'. Supported are '%s', '%s' and '%s'.", refType, SwissQRBillReferenceTypeQRR, SwissQRBillReferenceTypeSCOR, SwissQRBillReferenceTypeNON)
	}

	if utf8.RuneCountInString(bill.AdditionalInformation) > 140 {
		return "", tracederrors.TracedErrorf("The additional information is longer than 140 characters.")
	}

	if strings.ContainsAny(bill.AdditionalInformation, "\r\n") {
		return "", tracederrors.TracedErrorf("The additional information must not contain line breaks.")
	}

	lines := []string{"SPC", "0200", "1", iban}
	lines = append(lines, swissQRBillAddressLines(&bill.Creditor)...)
	lines = append(lines, swissQRBillAddressLines(nil)...) // Ultimate creditor: reserved for future use.
	lines = append(lines, amount, currency)
	lines = append(lines, swissQRBillAddressLines(bill.Debtor)...)
	lines = append(lines, refType, reference, bill.AdditionalInformation, "EPD")

	return strings.Join(lines, "\n"), nil
}
