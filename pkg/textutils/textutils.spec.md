# textutils specifications

These are the specifications for the [`textutils` package](README.md).

This document extends the [AGENTS.md](/AGENTS.md).

## Implementation

- The `ContainsPhoneNumber(toCheck string) (bool, error)` returns `true` if `toCheck` contains a phone number.
    - This function checks for the following formats:
        - Switzerland:
            - 0791112233
            - 079 111 22 33
            - 079 111 2233
            - 079/111 22 33
            - 079-111-22-33
            - 079.111.22.33
            - (079) 111 22 33
            - +41791112233
            - +41 79 111 22 33
            - +41 (0)79 111 22 33
            - +41-79-111-22-33
            - 0041791112233
            - 0041 79 111 22 33
            - 0041 (0)79 111 22 33
            - 044 123 45 67 (landline)
            - +41 44 123 45 67 (landline)
            - 0800 800 800 (service numbers, e.g. 0800, 0848, 0900)
        - Other European countries (international format only, `+` or `00` followed by the country code):
            - Albania: +355 69 123 4567
            - Andorra: +376 312 345
            - Austria: +43 664 1234567
            - Belarus: +375 29 123-45-67
            - Belgium: +32 470 12 34 56
            - Bosnia and Herzegovina: +387 61 123 456
            - Bulgaria: +359 88 123 4567
            - Croatia: +385 91 123 4567
            - Cyprus: +357 99 123456
            - Czechia: +420 601 123 456
            - Denmark: +45 12 34 56 78
            - Estonia: +372 5123 4567
            - Finland: +358 40 123 4567
            - France: +33 6 12 34 56 78
            - Germany: +49 170 1234567
            - Greece: +30 691 234 5678
            - Hungary: +36 20 123 4567
            - Iceland: +354 612 3456
            - Ireland: +353 85 123 4567
            - Italy: +39 312 345 6789
            - Kosovo: +383 44 123 456
            - Latvia: +371 2123 4567
            - Liechtenstein: +423 791 23 45
            - Lithuania: +370 612 34567
            - Luxembourg: +352 621 123 456
            - Malta: +356 9912 3456
            - Moldova: +373 621 12 345
            - Monaco: +377 99 12 34 56
            - Montenegro: +382 67 123 456
            - Netherlands: +31 6 12345678
            - North Macedonia: +389 70 123 456
            - Norway: +47 412 34 567
            - Poland: +48 512 345 678
            - Portugal: +351 912 345 678
            - Romania: +40 712 345 678
            - Russia: +7 912 345-67-89
            - San Marino: +378 66 66 12 12
            - Serbia: +381 64 123 4567
            - Slovakia: +421 912 345 678
            - Slovenia: +386 31 234 567
            - Spain: +34 612 34 56 78
            - Sweden: +46 70 123 45 67
            - Turkey: +90 532 123 45 67
            - Ukraine: +380 50 123 4567
            - United Kingdom: +44 7912 345678
            - Vatican City: +39 06 698 12345 (uses the Italian country code)
    - Allowed separators between digit groups are a space, a non-breaking space (U+00A0), `-`, `.` and `/`.
    - The optional `(0)` may directly follow the country code (e.g. `+41 (0)79 111 22 33`, `+44 (0)7912 345678`, `0049 (0)170 1234567`).
    - The area code of a national number may be written in brackets, e.g. `(079) 111 22 33`.
    - For other countries, the `+` may be replaced by `00` (e.g. `0049 170 1234567`).
    - For other countries, national formats (e.g. `0170 1234567`) are not detected,
      because they cannot be told apart from Swiss numbers or other digit sequences.
    - The number may be embedded in text, e.g. `Call me on 079 111 22 33.`
    - The number must not be part of a longer digit sequence.

## Number structure

- Swiss number: prefix plus 9 digits. The first of the 9 digits is `2`-`9`.
    - Prefix: `0` (national), `+41` or `0041` (international).
    - Landlines, mobile numbers and service numbers all follow this structure, e.g. `0800 800 800` is `0` + `800800800`.
    - The area, mobile and service codes are not checked against a list of known codes.
- Number of another European country: `+` or `00`, a supported country code, then 4 to 12 digits.
    - The supported country codes are the ones listed above. The Swiss code `41` is validated with the stricter Swiss rule.
    - The number of digits is not checked per country. The rule is lenient and can accept invalid numbers.
- The country code including `+` or `00` must be written without a separator inside, e.g. `00 41 79 111 22 33` is not a phone number.
- The trunk zero must be written in brackets and directly behind the country code, e.g. `+41 79 ...` or `+41 (0)79 ...`. The forms `+41 079 ...` and `0170 ...` with a country code are not valid.

## Matching rules

- The text is searched for candidates. A candidate is a maximal sequence of digit groups, each joined to the next by none or by exactly one separator.
    - A separator followed by anything else (including a second separator or a space after a slash) ends the candidate. Therefore `044 123 45 67 / 079 111 22 33` contains two candidates.
    - A candidate never starts directly behind a digit.
    - Punctuation and letters around the candidate (e.g. `Tel.:`, `(`, `)`, `,`) are not part of it.
    - A bracketed group is only part of a candidate as the first group with at least 2 digits (e.g. `(079)`) or as trunk zero `(0)`.
- A candidate is a phone number only as a whole. A part of a candidate is never matched. Therefore `079 111 22 33 44` and `1079 111 22 33` are not phone numbers.
- The candidate is normalized by removing the separators and the brackets. The trunk zero `(0)` is removed. The result must match the number structure above.

## Errors

- Empty strings, strings without a phone number and any other invalid input return `false` and a `nil` error.
- An error is only returned if the check itself fails, e.g. if an internal pattern cannot be compiled. Errors are created with [tracederrors](../tracederrors/README.md).

## Not phone numbers

These must return `false`:

- `""`, `Hello world`
- `079 111 22` (too few digits)
- `079 111 22 33 44` (too many digits)
- `0111112233` (first significant digit is `1`)
- `+41 079 111 22 33` (trunk zero without brackets)
- `+42 79 111 22 33` (unknown country code)
- `+1 202 555 0123` (not a European country)
- `00 41 79 111 22 33` (country code split by a space)
- `756.1234.5678.97` (Swiss social security number)
- `CH93 0076 2011 6238 5295 7` (IBAN)
- `2026-12-06`, `06.12.2026` (dates)
- `1234567890`
- `112`, `144` (short numbers)

## Not supported

- National formats of other countries (see above).
- Extensions like `079 111 22 33 ext. 12`.
- Non European countries.
- Validation of the number of digits per country.
