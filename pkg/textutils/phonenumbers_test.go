package textutils_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/asciich/asciichgolangpublic/pkg/textutils"
)

type phoneNumberTestCase struct {
	input string
	want  bool
}

func requirePhoneNumberTestCases(t *testing.T, testCases []phoneNumberTestCase) {
	t.Helper()

	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			got, err := textutils.ContainsPhoneNumber(tc.input)
			require.NoError(t, err)
			require.Equal(t, tc.want, got)
		})
	}
}

func Test_ContainsPhoneNumber_SwissMobile(t *testing.T) {
	requirePhoneNumberTestCases(t, []phoneNumberTestCase{
		{"0791112233", true},
		{"079 111 22 33", true},
		{"079 111 2233", true},
		{"079 1112233", true},
		{"079/111 22 33", true},
		{"079/1112233", true},
		{"079-111-22-33", true},
		{"079.111.22.33", true},
		{"(079) 111 22 33", true},
		{"079\u00a0111\u00a022\u00a033", true},
		{"+41791112233", true},
		{"+41 79 111 22 33", true},
		{"+41 79 111 2233", true},
		{"+41 79 1112233", true},
		{"+41-79-111-22-33", true},
		{"+41.79.111.22.33", true},
		{"+41 (0)79 111 22 33", true},
		{"+41(0)791112233", true},
		{"0041791112233", true},
		{"0041 79 111 22 33", true},
		{"0041 (0)79 111 22 33", true},
	})
}

func Test_ContainsPhoneNumber_SwissLandline(t *testing.T) {
	requirePhoneNumberTestCases(t, []phoneNumberTestCase{
		{"0441234567", true}, // 0 + 9 digits: compact form of "044 123 45 67".
		{"044 123 45 67", true},
		{"044/123 45 67", true},
		{"(044) 123 45 67", true},
		{"031 123 45 67", true},
		{"058 221 99 11", true},
		{"+41441234567", true}, // +41 + 9 digits: compact form of "+41 44 123 45 67".
		{"+41 44 123 45 67", true},
		{"0041 44 123 45 67", true},
		{"+41 (0)44 123 45 67", true},
	})
}

func Test_ContainsPhoneNumber_SwissTooShortOrTooLong(t *testing.T) {
	requirePhoneNumberTestCases(t, []phoneNumberTestCase{
		{"044123456", false},     // 0 + 8 digits: too short.
		{"04412345678", false},   // 0 + 10 digits: too long.
		{"0441234567 8", false},  // Joined to a further digit group: too long.
		{"+4144123456", false},   // +41 + 8 digits: too short.
		{"+411234567890", false}, // +41 + 10 digits: too long.
	})
}

func Test_ContainsPhoneNumber_SwissServiceNumbers(t *testing.T) {
	requirePhoneNumberTestCases(t, []phoneNumberTestCase{
		{"0800 800 800", true},
		{"0800800800", true},
		{"0848 848 848", true},
		{"0900 123 456", true},
		{"0878 123 456", true},
		{"+41 800 800 800", true},
		{"0041 848 848 848", true},
	})
}

func Test_ContainsPhoneNumber_EmbeddedInText(t *testing.T) {
	requirePhoneNumberTestCases(t, []phoneNumberTestCase{
		{"Call me on 079 111 22 33 tomorrow", true},
		{"Call me: 079 111 22 33.", true},
		{"(079 111 22 33)", true},
		{"Tel.: 079 111 22 33.", true},
		{"Tel:+41791112233", true},
		{"  079 111 22 33  ", true},
		{"Line one\n079 111 22 33\nLine three", true},
		{"Tel 044 123 45 67, Fax 044 123 45 68", true},
		{"044 123 45 67 / 079 111 22 33", true},
		{"079 111 22 33 (Mobile)", true},
		{"079 111 22 33 (2)", true},
	})
}

func Test_ContainsPhoneNumber_OtherEuropeanCountries(t *testing.T) {
	countries := []struct {
		country string
		number  string
	}{
		{"Albania", "+355 69 123 4567"},
		{"Andorra", "+376 312 345"},
		{"Austria", "+43 664 1234567"},
		{"Belarus", "+375 29 123-45-67"},
		{"Belgium", "+32 470 12 34 56"},
		{"Bosnia and Herzegovina", "+387 61 123 456"},
		{"Bulgaria", "+359 88 123 4567"},
		{"Croatia", "+385 91 123 4567"},
		{"Cyprus", "+357 99 123456"},
		{"Czechia", "+420 601 123 456"},
		{"Denmark", "+45 12 34 56 78"},
		{"Estonia", "+372 5123 4567"},
		{"Finland", "+358 40 123 4567"},
		{"France", "+33 6 12 34 56 78"},
		{"Germany", "+49 170 1234567"},
		{"Greece", "+30 691 234 5678"},
		{"Hungary", "+36 20 123 4567"},
		{"Iceland", "+354 612 3456"},
		{"Ireland", "+353 85 123 4567"},
		{"Italy", "+39 312 345 6789"},
		{"Kosovo", "+383 44 123 456"},
		{"Latvia", "+371 2123 4567"},
		{"Liechtenstein", "+423 791 23 45"},
		{"Lithuania", "+370 612 34567"},
		{"Luxembourg", "+352 621 123 456"},
		{"Malta", "+356 9912 3456"},
		{"Moldova", "+373 621 12 345"},
		{"Monaco", "+377 99 12 34 56"},
		{"Montenegro", "+382 67 123 456"},
		{"Netherlands", "+31 6 12345678"},
		{"North Macedonia", "+389 70 123 456"},
		{"Norway", "+47 412 34 567"},
		{"Poland", "+48 512 345 678"},
		{"Portugal", "+351 912 345 678"},
		{"Romania", "+40 712 345 678"},
		{"Russia", "+7 912 345-67-89"},
		{"San Marino", "+378 66 66 12 12"},
		{"Serbia", "+381 64 123 4567"},
		{"Slovakia", "+421 912 345 678"},
		{"Slovenia", "+386 31 234 567"},
		{"Spain", "+34 612 34 56 78"},
		{"Sweden", "+46 70 123 45 67"},
		{"Turkey", "+90 532 123 45 67"},
		{"Ukraine", "+380 50 123 4567"},
		{"United Kingdom", "+44 7912 345678"},
		{"Vatican City", "+39 06 698 12345"},
	}

	for _, country := range countries {
		t.Run(country.country+" with plus", func(t *testing.T) {
			got, err := textutils.ContainsPhoneNumber(country.number)
			require.NoError(t, err)
			require.True(t, got)
		})

		t.Run(country.country+" with 00", func(t *testing.T) {
			got, err := textutils.ContainsPhoneNumber(strings.Replace(country.number, "+", "00", 1))
			require.NoError(t, err)
			require.True(t, got)
		})
	}

	t.Run("with trunk zero", func(t *testing.T) {
		requirePhoneNumberTestCases(t, []phoneNumberTestCase{
			{"+44 (0)7912 345678", true},
			{"+49 (0)170 1234567", true},
			{"0049 (0)170 1234567", true},
			{"(0)170 1234567", false},
			{"+49 170 (0)1234567", false},
		})
	})

	t.Run("embedded in text", func(t *testing.T) {
		requirePhoneNumberTestCases(t, []phoneNumberTestCase{
			{"Bitte ruf mich an: +49 170 1234567.", true},
			{"Call +44 7912 345678, thanks", true},
		})
	})
}

func Test_ContainsPhoneNumber_NotAPhoneNumber(t *testing.T) {
	requirePhoneNumberTestCases(t, []phoneNumberTestCase{
		{"", false},
		{"Hello world", false},
		{"079 111 22", false},
		{"079 111 22 33 44", false},
		{"1079 111 22 33", false},
		{"+41 79 111 22 33 44", false},
		{"+41 79 111 22", false},
		{"0041 79 111 22", false},
		{"0111112233", false},
		{"+41 079 111 22 33", false},
		{"+42 79 111 22 33", false},
		{"00 41 79 111 22 33", false},
		{"+1 202 555 0123", false},
		{"756.1234.5678.97", false},
		{"CH93 0076 2011 6238 5295 7", false},
		{"CH56 0483 5012 3456 7800 9", false},
		{"DE89 3704 0044 0532 0130 00", false},
		{"2026-12-06", false},
		{"06.12.2026", false},
		{"Meeting at 14:30", false},
		{"1234567890", false},
		{"112", false},
		{"144", false},
		{"12+41791112233", false},
	})
}
