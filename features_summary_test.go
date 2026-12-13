package main

import (
	"strconv"
	"strings"
	"testing"
)

const (
	featuresPath         = "FEATURES.md"
	featuresLegendTitle  = "Status legend"
	featuresSummaryTitle = "Summary"
	featuresTableHead    = "Feature"
	featuresStatusColumn = 1

	totalLabel   = "Total features"
	greenEmoji   = "🟢"
	yellowEmoji  = "🟡"
	redEmoji     = "🔴"
	plannedEmoji = "⚪"
)

// featuresStatusLabels maps each status emoji of FEATURES.md to the label of
// its count bullet in the Summary section.
var featuresStatusLabels = map[string]string{
	greenEmoji:   "🟢 Fully functional",
	yellowEmoji:  "🟡 Partially functional",
	redEmoji:     "🔴 Broken",
	plannedEmoji: "⚪ Planned",
}

// TestFeaturesSummary_MatchesRows pins that the Summary counts of FEATURES.md
// are the counts its tables carry: by 2026-12-13 the summary had drifted eight
// features behind the rows.
func TestFeaturesSummary_MatchesRows(t *testing.T) {
	t.Parallel()

	features := readRegistryFile(t, featuresPath)
	rows := featureStatuses(t, features)
	summary := featuresSummaryCounts(t, features)

	if len(summary) != len(featuresStatusLabels)+1 {
		t.Fatalf("%s Summary carries %d count bullets, want %d: %v",
			featuresPath, len(summary), len(featuresStatusLabels)+1, summary)
	}

	total := 0

	for emoji, label := range featuresStatusLabels {
		if summary[label] != rows[emoji] {
			t.Fatalf("%s Summary says %d for %q, its tables carry %d: update the Summary",
				featuresPath, summary[label], label, rows[emoji])
		}

		total += rows[emoji]
	}

	for emoji := range rows {
		if _, known := featuresStatusLabels[emoji]; !known {
			t.Fatalf("%s carries a row with the unknown status emoji %q", featuresPath, emoji)
		}
	}

	if summary[totalLabel] != total {
		t.Fatalf("%s Summary says %d total features, its tables carry %d: update the Summary",
			featuresPath, summary[totalLabel], total)
	}
}

// isTableFrame reports whether a first cell belongs to a table's head or
// separator row rather than to a feature.
func isTableFrame(first string) bool {
	trimmed := strings.TrimSpace(first)

	return trimmed == featuresTableHead || strings.Trim(trimmed, "-: ") == ""
}

// leadingDigits returns the integer that opens a Summary bullet's value.
func leadingDigits(value string) string {
	digits, _, _ := strings.Cut(strings.Trim(value, " *"), " ")

	return digits
}

// featureStatuses counts the data rows of every FEATURES.md table per status
// emoji; the legend table is not a feature table.
func featureStatuses(t *testing.T, features string) map[string]int {
	t.Helper()

	counts := map[string]int{}
	inLegend := false

	for line := range strings.SplitSeq(features, "\n") {
		if title, isSection := strings.CutPrefix(line, "## "); isSection {
			inLegend = title == featuresLegendTitle
		}

		if inLegend || !strings.HasPrefix(line, "| ") {
			continue
		}

		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if isTableFrame(cells[0]) {
			continue
		}

		if len(cells) <= featuresStatusColumn {
			t.Fatalf("%s row %q has %d cells, want more than %d", featuresPath, line, len(cells), featuresStatusColumn)
		}

		emoji, _, _ := strings.Cut(strings.TrimSpace(cells[featuresStatusColumn]), " ")
		counts[emoji]++
	}

	return counts
}

// featuresSummaryCounts reads the count of every "- ...: N" bullet of the
// Summary section, keyed by the bullet's label without bullet and bold marks.
func featuresSummaryCounts(t *testing.T, features string) map[string]int {
	t.Helper()

	counts := map[string]int{}
	inSummary := false

	for line := range strings.SplitSeq(features, "\n") {
		if title, isSection := strings.CutPrefix(line, "## "); isSection {
			inSummary = title == featuresSummaryTitle
		}

		if !inSummary || !strings.HasPrefix(line, "- ") {
			continue
		}

		label, value, found := strings.Cut(line, ":")
		if !found {
			continue
		}

		count, err := strconv.Atoi(leadingDigits(value))
		if err != nil {
			t.Fatalf("%s Summary bullet %q carries no count: %v", featuresPath, line, err)
		}

		counts[strings.Trim(label, " -*")] = count
	}

	return counts
}
