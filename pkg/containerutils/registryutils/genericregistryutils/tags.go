package genericregistryutils

import (
	"cmp"
	"regexp"
	"slices"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

// A version pinned tag is an optional prefix followed by a version,
// e.g. "26.04", "base-20260419.0.517065" or "20261203_230241".
// The numbers of the version are separated by dots or underscores.
// The prefix is matched lazily so the version always is the longest numeric ending of the tag.
var versionPinnedTagRegex = regexp.MustCompile(`^(.*?)(\d+(?:[._]\d+)*)$`)

type parsedTag struct {
	tag     string
	prefix  string
	version string
}

// ParseVersionPinnedTag splits a version pinned tag into its prefix and version.
//
// A tag is version pinned if it consists of an optional prefix followed by a version.
// The version consists of numbers separated by dots or underscores.
//
// Examples:
//   - "26.04" returns prefix "" and version "26.04".
//   - "base-20260419.0.517065" returns prefix "base-" and version "20260419.0.517065".
//   - "20261203_230241" returns prefix "" and version "20261203_230241".
//   - "latest", "noble" and "3.12-slim" are not version pinned.
func ParseVersionPinnedTag(tag string) (prefix string, version string, isVersionPinned bool) {
	match := versionPinnedTagRegex.FindStringSubmatch(tag)
	if match == nil {
		return "", "", false
	}

	return match[1], match[2], true
}

// IsVersionPinnedTag returns true if the tag is version pinned (see ParseVersionPinnedTag).
func IsVersionPinnedTag(tag string) bool {
	_, _, ret := ParseVersionPinnedTag(tag)
	return ret
}

// GetTagToResolve returns the tag whose digest has to be resolved to find the newest version pinned tag.
//
//   - A version pinned tag without prefix like "24.10" is replaced by "latest" since the newest release is wanted.
//   - Any other tag like "latest" or "noble" is returned unchanged.
//
// Version pinned tags with a prefix like "base-20260419.0.517065" are not resolved by digest.
// For them the newest tag with the same prefix is searched, see FindNewestVersionPinnedTagByPrefix.
func GetTagToResolve(tag string) (string, error) {
	if tag == "" {
		return "", tracederrors.TracedErrorEmptyString("tag")
	}

	prefix, _, isVersionPinned := ParseVersionPinnedTag(tag)
	if isVersionPinned && prefix == "" {
		return "latest", nil
	}

	return tag, nil
}

func compareNumberStrings(a string, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")

	if c := cmp.Compare(len(a), len(b)); c != 0 {
		return c
	}

	return strings.Compare(a, b)
}

// splitVersion splits a version like "20261203_230241" or "26.04" into its numbers.
func splitVersion(version string) []string {
	return strings.FieldsFunc(version, func(r rune) bool {
		return r == '.' || r == '_'
	})
}

// CompareVersions compares two versions like "26.04", "20261129.0.632636" or "20261203_230241" numerically.
//
// The numbers can be separated by dots or underscores.
// Returns a positive number if a is newer than b, a negative number if a is older than b and 0 if they are equal.
// A more specific version ("3.23.1") is newer than a less specific one ("3.23").
func CompareVersions(a string, b string) int {
	aParts := splitVersion(a)
	bParts := splitVersion(b)

	for i := range min(len(aParts), len(bParts)) {
		if c := compareNumberStrings(aParts[i], bParts[i]); c != 0 {
			return c
		}
	}

	if c := cmp.Compare(len(aParts), len(bParts)); c != 0 {
		return c
	}

	// Numerically equal like "26.04" and "26.4". Compare the text to get a stable result.
	return strings.Compare(a, b)
}

// compareParsedTags returns a positive number if a is preferred over b.
//
// Tags without prefix are always preferred over tags with a prefix.
// Otherwise the newer version wins.
func compareParsedTags(a parsedTag, b parsedTag) int {
	if a.prefix != b.prefix {
		if a.prefix == "" {
			return 1
		}

		if b.prefix == "" {
			return -1
		}

		if c := CompareVersions(a.version, b.version); c != 0 {
			return c
		}

		return strings.Compare(a.prefix, b.prefix)
	}

	if c := CompareVersions(a.version, b.version); c != 0 {
		return c
	}

	return strings.Compare(a.tag, b.tag)
}

func pickNewest(candidates []parsedTag) (parsedTag, bool) {
	if len(candidates) == 0 {
		return parsedTag{}, false
	}

	ret := candidates[0]
	for _, candidate := range candidates[1:] {
		if compareParsedTags(candidate, ret) > 0 {
			ret = candidate
		}
	}

	return ret, true
}

// SortVersionPinnedTagsPreferredFirst returns only the version pinned tags, the preferred one first.
//
// Tags without prefix (e.g. "26.04") come before tags with a prefix (e.g. "base-20261129.0.632636").
// Within these groups the newest version comes first.
// "latest" and other non version pinned tags are removed.
func SortVersionPinnedTagsPreferredFirst(tags []string) []string {
	candidates := []parsedTag{}
	for _, tag := range tags {
		prefix, version, isVersionPinned := ParseVersionPinnedTag(tag)
		if isVersionPinned {
			candidates = append(candidates, parsedTag{tag: tag, prefix: prefix, version: version})
		}
	}

	slices.SortFunc(candidates, func(a, b parsedTag) int {
		return compareParsedTags(b, a)
	})

	ret := make([]string, 0, len(candidates))
	for _, candidate := range candidates {
		ret = append(ret, candidate.tag)
	}

	return ret
}

// FindNewestVersionPinnedTagByPrefix returns the newest version pinned tag out of tags which has exactly the given prefix.
//
// The prefix may be empty to only consider tags which are a version only (e.g. "26.04" or "20261203_230241").
// "latest" and other non version pinned tags are never returned.
// An error is returned if no version pinned tag with the given prefix exists.
func FindNewestVersionPinnedTagByPrefix(tags []string, prefix string) (string, error) {
	candidates := []parsedTag{}
	for _, tag := range tags {
		tagPrefix, version, isVersionPinned := ParseVersionPinnedTag(tag)
		if isVersionPinned && tagPrefix == prefix {
			candidates = append(candidates, parsedTag{tag: tag, prefix: tagPrefix, version: version})
		}
	}

	newest, found := pickNewest(candidates)
	if !found {
		return "", tracederrors.TracedErrorf("No version pinned tag with prefix '%s' found.", prefix)
	}

	return newest.tag, nil
}

// FindNewestVersionPinnedTagByDigest returns the newest version pinned tag out of tagDigests
// (tag name -> digest) which has the given digest.
//
// Tags without prefix (e.g. "26.04") are preferred. Only if there is none the tags with a prefix
// (e.g. "base-20261129.0.632636") are considered.
// "latest" and other non version pinned tags are never returned.
// An error is returned if no version pinned tag has the given digest.
func FindNewestVersionPinnedTagByDigest(tagDigests map[string]string, digest string) (string, error) {
	if digest == "" {
		return "", tracederrors.TracedErrorEmptyString("digest")
	}

	candidates := []parsedTag{}
	for tag, tagDigest := range tagDigests {
		if tagDigest != digest {
			continue
		}

		prefix, version, isVersionPinned := ParseVersionPinnedTag(tag)
		if isVersionPinned {
			candidates = append(candidates, parsedTag{tag: tag, prefix: prefix, version: version})
		}
	}

	newest, found := pickNewest(candidates)
	if !found {
		return "", tracederrors.TracedErrorf("No version pinned tag with digest '%s' found.", digest)
	}

	return newest.tag, nil
}
