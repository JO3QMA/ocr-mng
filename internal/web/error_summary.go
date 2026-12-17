package web

import "strings"

// dashboardErrorSummaryMaxRunes is the maximum length of the dashboard failed-banner
// error summary. When truncated, the result is (max-1) runes plus U+2026 HORIZONTAL
// ELLIPSIS, for at most max runes total including the ellipsis.
const dashboardErrorSummaryMaxRunes = 140

// normalizeErrorWhitespace collapses runs of Unicode whitespace to a single ASCII space.
func normalizeErrorWhitespace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// dashboardErrorSummary prepares ErrorMessage for the dashboard list: whitespace is
// normalized, then the text is limited to dashboardErrorSummaryMaxRunes runes (adding …
// when shortened).
func dashboardErrorSummary(msg string) string {
	normalized := normalizeErrorWhitespace(msg)
	runes := []rune(normalized)
	if len(runes) <= dashboardErrorSummaryMaxRunes {
		return normalized
	}
	return string(runes[:dashboardErrorSummaryMaxRunes-1]) + "…"
}
