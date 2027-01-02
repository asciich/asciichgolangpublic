package qrcodeutils

import (
	"context"
	"fmt"
	"math"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/logging"
	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
	"github.com/asciich/asciichgolangpublic/pkg/urlsutils"
)

var phoneNumberRegex = regexp.MustCompile(`^\+?[0-9 ()./-]+$`)

// Escapes every rune contained in special by a leading backslash.
func escapeChars(s string, special string) string {
	var sb strings.Builder
	for _, r := range s {
		if strings.ContainsRune(special, r) {
			sb.WriteRune('\\')
		}
		sb.WriteRune(r)
	}

	return sb.String()
}

// Escapes text values as used in vCard and iCalendar.
func escapeText(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = escapeChars(s, `\;,`)
	return strings.ReplaceAll(s, "\n", `\n`)
}

func escapeWiFi(s string) string {
	return escapeChars(s, `\;,:"`)
}

func escapeMeCard(s string) string {
	return escapeChars(s, `\;,:"`)
}

func escapeMailtoValue(s string) string {
	return strings.ReplaceAll(url.QueryEscape(s), "+", "%20")
}

func normalizePhoneNumber(number string) (string, error) {
	if number == "" {
		return "", tracederrors.TracedErrorEmptyString("number")
	}

	number = strings.TrimSpace(number)
	if !phoneNumberRegex.MatchString(number) {
		return "", tracederrors.TracedErrorf("Invalid phone number '%s'.", number)
	}

	var sb strings.Builder
	digits := 0
	for _, r := range number {
		if r >= '0' && r <= '9' {
			digits++
			sb.WriteRune(r)
		} else if r == '+' {
			sb.WriteRune(r)
		}
	}

	if digits == 0 {
		return "", tracederrors.TracedErrorf("Phone number '%s' contains no digits.", number)
	}

	return sb.String(), nil
}

func normalizeEmailAddress(address string) (string, error) {
	if address == "" {
		return "", tracederrors.TracedErrorEmptyString("address")
	}

	parsed, err := mail.ParseAddress(address)
	if err != nil {
		return "", tracederrors.TracedErrorf("Invalid email address '%s': %w", address, err)
	}

	return parsed.Address, nil
}

func normalizeUrl(ctx context.Context, rawUrl string) (string, error) {
	if rawUrl == "" {
		return "", tracederrors.TracedErrorEmptyString("url")
	}

	parsed, err := urlsutils.ParseUrl(ctx, rawUrl, GetUrlParseOptions())
	if err != nil {
		return "", err
	}

	logging.LogInfoByCtxf(ctx, "Use URL '%s' for QR code.", parsed.Redacted())

	return parsed.String(), nil
}

func textPayload(text string) (string, error) {
	if text == "" {
		return "", tracederrors.TracedErrorEmptyString("text")
	}

	return text, nil
}

func urlPayload(ctx context.Context, rawUrl string) (string, error) {
	return normalizeUrl(ctx, rawUrl)
}

func emailPayload(address string, subject string, body string) (string, error) {
	address, err := normalizeEmailAddress(address)
	if err != nil {
		return "", err
	}

	params := []string{}
	if subject != "" {
		params = append(params, "subject="+escapeMailtoValue(subject))
	}
	if body != "" {
		params = append(params, "body="+escapeMailtoValue(body))
	}

	ret := "mailto:" + address
	if len(params) > 0 {
		ret += "?" + strings.Join(params, "&")
	}

	return ret, nil
}

func phonePayload(number string) (string, error) {
	number, err := normalizePhoneNumber(number)
	if err != nil {
		return "", err
	}

	return "tel:" + number, nil
}

func smsPayload(number string, message string) (string, error) {
	number, err := normalizePhoneNumber(number)
	if err != nil {
		return "", err
	}

	return "SMSTO:" + number + ":" + message, nil
}

func wifiPayload(ssid string, password string, encryption string, hidden bool) (string, error) {
	if ssid == "" {
		return "", tracederrors.TracedErrorEmptyString("ssid")
	}

	var enc string
	switch strings.ToLower(encryption) {
	case "", "wpa":
		enc = WiFiEncryptionWPA
	case "wep":
		enc = WiFiEncryptionWEP
	case "nopass":
		enc = WiFiEncryptionNone
	default:
		return "", tracederrors.TracedErrorf("Unsupported Wi-Fi encryption '%s'. Supported are '%s', '%s' and '%s'.", encryption, WiFiEncryptionWPA, WiFiEncryptionWEP, WiFiEncryptionNone)
	}

	if enc == WiFiEncryptionNone && password != "" {
		return "", tracederrors.TracedErrorf("A password is not allowed for the Wi-Fi encryption '%s'.", enc)
	}

	if enc != WiFiEncryptionNone && password == "" {
		return "", tracederrors.TracedErrorf("A password is required for the Wi-Fi encryption '%s'.", enc)
	}

	ret := "WIFI:T:" + enc + ";S:" + escapeWiFi(ssid) + ";"
	if password != "" {
		ret += "P:" + escapeWiFi(password) + ";"
	}
	if hidden {
		ret += "H:true;"
	}
	ret += ";"

	return ret, nil
}

// Validates the contact and returns a normalized copy.
func prepareContact(ctx context.Context, contact *Contact) (*Contact, error) {
	if contact == nil {
		return nil, tracederrors.TracedErrorNil("contact")
	}

	if contact.FirstName == "" && contact.LastName == "" {
		return nil, tracederrors.TracedErrorf("The contact needs at least a first name or a last name.")
	}

	ret := *contact

	var err error
	if ret.Phone != "" {
		ret.Phone, err = normalizePhoneNumber(ret.Phone)
		if err != nil {
			return nil, err
		}
	}

	if ret.Email != "" {
		ret.Email, err = normalizeEmailAddress(ret.Email)
		if err != nil {
			return nil, err
		}
	}

	if ret.Url != "" {
		ret.Url, err = normalizeUrl(ctx, ret.Url)
		if err != nil {
			return nil, err
		}
	}

	return &ret, nil
}

func vcardPayload(ctx context.Context, contact *Contact) (string, error) {
	c, err := prepareContact(ctx, contact)
	if err != nil {
		return "", err
	}

	lines := []string{
		"BEGIN:VCARD",
		"VERSION:3.0",
		fmt.Sprintf("N:%s;%s;;;", escapeText(c.LastName), escapeText(c.FirstName)),
		"FN:" + escapeText(strings.TrimSpace(c.FirstName+" "+c.LastName)),
	}

	optional := []struct {
		prefix string
		value  string
		format func(string) string
	}{
		{"ORG:", c.Organization, escapeText},
		{"TITLE:", c.Title, escapeText},
		{"TEL:", c.Phone, escapeText},
		{"EMAIL:", c.Email, escapeText},
		{"URL:", c.Url, escapeText},
		{"ADR:", c.Address, func(s string) string { return ";;" + escapeText(s) + ";;;;" }},
		{"NOTE:", c.Note, escapeText},
	}
	for _, o := range optional {
		if o.value != "" {
			lines = append(lines, o.prefix+o.format(o.value))
		}
	}

	lines = append(lines, "END:VCARD")

	return strings.Join(lines, "\r\n"), nil
}

func mecardPayload(ctx context.Context, contact *Contact) (string, error) {
	c, err := prepareContact(ctx, contact)
	if err != nil {
		return "", err
	}

	nameParts := []string{}
	if c.LastName != "" {
		nameParts = append(nameParts, escapeMeCard(c.LastName))
	}
	if c.FirstName != "" {
		nameParts = append(nameParts, escapeMeCard(c.FirstName))
	}

	fields := []string{"N:" + strings.Join(nameParts, ",")}

	optional := []struct {
		prefix string
		value  string
		format func(string) string
	}{
		{"TEL:", c.Phone, escapeMeCard},
		{"EMAIL:", c.Email, escapeMeCard},
		{"URL:", c.Url, func(s string) string { return escapeChars(s, `\;,`) }},
		{"ORG:", c.Organization, escapeMeCard},
		{"ADR:", c.Address, escapeMeCard},
		{"NOTE:", c.Note, escapeMeCard},
	}
	for _, o := range optional {
		if o.value != "" {
			fields = append(fields, o.prefix+o.format(o.value))
		}
	}

	return "MECARD:" + strings.Join(fields, ";") + ";;", nil
}

func geoPayload(latitude float64, longitude float64) (string, error) {
	if math.IsNaN(latitude) || latitude < -90 || latitude > 90 {
		return "", tracederrors.TracedErrorf("Invalid latitude '%v'. Must be between -90 and 90.", latitude)
	}

	if math.IsNaN(longitude) || longitude < -180 || longitude > 180 {
		return "", tracederrors.TracedErrorf("Invalid longitude '%v'. Must be between -180 and 180.", longitude)
	}

	return "geo:" + strconv.FormatFloat(latitude, 'f', -1, 64) + "," + strconv.FormatFloat(longitude, 'f', -1, 64), nil
}

func eventPayload(event *Event) (string, error) {
	if event == nil {
		return "", tracederrors.TracedErrorNil("event")
	}

	if event.Summary == "" {
		return "", tracederrors.TracedErrorEmptyString("event.Summary")
	}

	if event.Start.IsZero() {
		return "", tracederrors.TracedErrorf("The event start time must be set.")
	}

	if !event.End.IsZero() && event.End.Before(event.Start) {
		return "", tracederrors.TracedErrorf("The event end '%s' is before the start '%s'.", event.End, event.Start)
	}

	const timeFormat = "20060102T150405Z"

	lines := []string{
		"BEGIN:VEVENT",
		"SUMMARY:" + escapeText(event.Summary),
		"DTSTART:" + event.Start.UTC().Format(timeFormat),
	}

	if !event.End.IsZero() {
		lines = append(lines, "DTEND:"+event.End.UTC().Format(timeFormat))
	}

	if event.Location != "" {
		lines = append(lines, "LOCATION:"+escapeText(event.Location))
	}

	if event.Description != "" {
		lines = append(lines, "DESCRIPTION:"+escapeText(event.Description))
	}

	lines = append(lines, "END:VEVENT")

	return strings.Join(lines, "\r\n"), nil
}
