package genericcveutils

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/asciich/asciichgolangpublic/pkg/tracederrors"
)

const (
	humanDescriptionMaxLength = 400
	humanLineWidth            = 88
	humanLabelWidth           = 11
	humanProductIndent        = "      "
)

// Formats the information for humans. The description is shortened, the JSON output has the full text.
// Git commit ranges are only counted. The JSON output has the full list.
func FormatHuman(info *Information) (string, error) {
	if info == nil {
		return "", tracederrors.TracedErrorNil("info")
	}

	var sb strings.Builder

	fmt.Fprintf(&sb, "%s  [%s]\n", info.Id, info.State)
	writeField(&sb, "URL:", info.Url)

	sb.WriteString("About:\n")
	sb.WriteString(wrapText(shortenText(info.Description, humanDescriptionMaxLength), humanLineWidth, "  "))
	sb.WriteString("\n")

	if info.State != StateRejected {
		writeScore(&sb, info.Score)
		writeKev(&sb, info.Kev)
		writeAffected(&sb, info)
	}

	if len(info.Notes) > 0 {
		sb.WriteString("Notes:\n")
		for _, note := range info.Notes {
			fmt.Fprintf(&sb, "  - %s\n", note)
		}
	}

	return sb.String(), nil
}

// Formats the information as indented JSON.
func FormatJson(info *Information) (string, error) {
	if info == nil {
		return "", tracederrors.TracedErrorNil("info")
	}

	data, err := json.MarshalIndent(info, "", "  ")
	if err != nil {
		return "", tracederrors.TracedErrorf("Failed to format '%s' as JSON: %w", info.Id, err)
	}

	return string(data) + "\n", nil
}

// The label must include the trailing colon.
func writeField(sb *strings.Builder, label string, value string) {
	fmt.Fprintf(sb, "%-*s%s\n", humanLabelWidth, label, value)
}

func writeScore(sb *strings.Builder, score *Score) {
	if score == nil {
		writeField(sb, "Score:", "n/a (not scored yet)")
		return
	}

	value := fmt.Sprintf("%.1f", score.Score)
	if score.Severity != "" {
		value += " " + score.Severity
	}
	value += fmt.Sprintf(" (CVSS %s, source: %s)", score.Version, score.Source)

	writeField(sb, "Score:", value)

	if score.Vector != "" {
		fmt.Fprintf(sb, "%s%s\n", strings.Repeat(" ", humanLabelWidth), score.Vector)
	}
}

func writeKev(sb *strings.Builder, kev *KevStatus) {
	if kev == nil {
		writeField(sb, "Exploited:", "unknown (CISA KEV not checked or lookup failed)")
		return
	}

	if !kev.Listed {
		writeField(sb, "Exploited:", "not listed in the CISA Known Exploited Vulnerabilities (KEV) catalog")
		return
	}

	details := []string{}
	if kev.DateAdded != "" {
		details = append(details, "added "+kev.DateAdded)
	}
	if kev.DueDate != "" {
		details = append(details, "due "+kev.DueDate)
	}
	if kev.KnownRansomwareCampaignUse != "" && !strings.EqualFold(kev.KnownRansomwareCampaignUse, "unknown") {
		details = append(details, "ransomware use: "+kev.KnownRansomwareCampaignUse)
	}

	value := "YES - listed in CISA KEV, known to be exploited in the wild"
	if len(details) > 0 {
		value += " (" + strings.Join(details, ", ") + ")"
	}

	writeField(sb, "Exploited:", value)

	if kev.RequiredAction != "" {
		sb.WriteString(wrapText("Action: "+kev.RequiredAction, humanLineWidth, strings.Repeat(" ", humanLabelWidth)))
		sb.WriteString("\n")
	}
}

func writeAffected(sb *strings.Builder, info *Information) {
	header := "Affected versions:"
	if info.AffectedSource != "" {
		header = fmt.Sprintf("Affected versions (source: %s):", info.AffectedSource)
	}

	sb.WriteString(header + "\n")

	if len(info.Affected) == 0 {
		sb.WriteString("  n/a (no version data available)\n")
		return
	}

	for _, product := range info.Affected {
		writeAffectedProduct(sb, product)
	}
}

// Products with readable versions only are written on one line.
// Products with fixed versions or git commit ranges get one line per kind.
func writeAffectedProduct(sb *strings.Builder, product AffectedProduct) {
	if len(product.FixedIn) == 0 && len(product.CommitRanges) == 0 {
		fmt.Fprintf(sb, "  - %s: %s\n", product.Name, strings.Join(product.Versions, "; "))
		return
	}

	fmt.Fprintf(sb, "  - %s\n", product.Name)

	if len(product.Versions) > 0 {
		text := "affected: " + strings.Join(product.Versions, "; ")

		// A plain version next to fixed versions is the version introducing the issue.
		if len(product.FixedIn) > 0 && allPlainVersions(product.Versions) {
			text = "affected: since " + strings.Join(product.Versions, ", ")
		}

		sb.WriteString(wrapText(text, humanLineWidth, humanProductIndent))
		sb.WriteString("\n")
	}

	if len(product.FixedIn) > 0 {
		sb.WriteString(wrapText("fixed in: "+strings.Join(product.FixedIn, ", "), humanLineWidth, humanProductIndent))
		sb.WriteString("\n")
	}

	if len(product.CommitRanges) > 0 {
		fmt.Fprintf(sb, "%s%d git commit range(s), see the JSON output for details\n", humanProductIndent, len(product.CommitRanges))
	}
}

// True if no version is a range, e.g. "2.6.15" but not ">= 1.0, < 2.0".
func allPlainVersions(versions []string) bool {
	for _, version := range versions {
		if strings.ContainsAny(version, "<>= ") {
			return false
		}
	}

	return true
}

// Collapses all whitespace and cuts the text at a word boundary if it is longer than maxLength.
func shortenText(text string, maxLength int) string {
	collapsed := strings.Join(strings.Fields(text), " ")

	runes := []rune(collapsed)
	if len(runes) <= maxLength {
		return collapsed
	}

	cut := string(runes[:maxLength])
	index := strings.LastIndex(cut, " ")
	if index > 0 {
		cut = cut[:index]
	}

	return cut + " ..."
}

// Wraps the text at the given width. Every line starts with the indent. The result has no trailing newline.
func wrapText(text string, width int, indent string) string {
	words := strings.Fields(text)
	if len(words) == 0 {
		return indent
	}

	lines := []string{}
	line := indent
	lineHasWord := false

	for _, word := range words {
		if lineHasWord && len(line)+1+len(word) > width {
			lines = append(lines, line)
			line = indent + word
			continue
		}

		if lineHasWord {
			line += " "
		}

		line += word
		lineHasWord = true
	}

	lines = append(lines, line)

	return strings.Join(lines, "\n")
}
