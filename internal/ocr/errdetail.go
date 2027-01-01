package ocr

import (
	"regexp"
	"strconv"
	"strings"
)

var (
	subtaskErrorLineRE    = regexp.MustCompile(`(?i)subtask error`)
	llmCompletionErrorRE  = regexp.MustCompile(`(?i)llm completion error`)
	budgetGuardrailTextRE = regexp.MustCompile(`(?i)budget[\s_-]?guardrail|billing_error|payment required|\bhttp[:\s]+402\b|\bstatus(?:\s+code)?[:\s]*402\b`)
)

// FailureDetailLines collects human-readable failure hints from OCR JSON and CLI text.
// auxiliaryText is typically stderr or a stored error_message that may repeat generic OCR exit text.
func FailureDetailLines(r Result, auxiliaryText string) []string {
	return failureDetailLines(r, auxiliaryText, true)
}

func failureDetailLines(r Result, auxiliaryText string, includeManifestFailed bool) []string {
	seen := make(map[string]struct{})
	var lines []string
	add := func(s string) {
		s = strings.TrimSpace(s)
		if s == "" {
			return
		}
		if _, ok := seen[s]; ok {
			return
		}
		seen[s] = struct{}{}
		lines = append(lines, s)
	}
	for _, w := range r.Warnings.Actionable() {
		add(w.Display())
	}
	if includeManifestFailed {
		for _, item := range r.Manifest.Coverage.Failed {
			path := strings.TrimSpace(item.Path)
			reason := strings.TrimSpace(item.Reason)
			switch {
			case path != "" && reason != "":
				add(path + ": " + reason)
			case reason != "":
				add(reason)
			case path != "":
				add(path)
			}
		}
	}
	for _, req := range r.RetryReport.Requests {
		if line := retryRequestFailureLine(req); line != "" {
			add(line)
		}
	}
	if msg := strings.TrimSpace(r.Message); msg != "" {
		add(msg)
	}
	for _, line := range interestingFailureLines(auxiliaryText) {
		add(line)
	}
	return lines
}

func retryRequestFailureLine(req RetryRequest) string {
	att := lastFailedAttempt(req.Attempts)
	if att == nil {
		return ""
	}
	path := strings.TrimSpace(req.FilePath)
	var parts []string
	if att.StatusCode > 0 {
		parts = append(parts, formatHTTPFailure(att.StatusCode, att.ErrorClass))
	} else if c := strings.TrimSpace(att.ErrorClass); c != "" {
		parts = append(parts, c)
	}
	if len(parts) == 0 {
		return ""
	}
	line := strings.Join(parts, " ")
	if path != "" {
		return path + ": " + line
	}
	return line
}

func formatHTTPFailure(code int, errorClass string) string {
	if code <= 0 {
		return strings.TrimSpace(errorClass)
	}
	ec := strings.TrimSpace(errorClass)
	if ec != "" {
		return "HTTP " + strconv.Itoa(code) + " (" + ec + ")"
	}
	return "HTTP " + strconv.Itoa(code)
}

func lastFailedAttempt(attempts []RetryAttempt) *RetryAttempt {
	if n := len(attempts); n > 0 {
		last := attempts[n-1]
		if isRetrySucceeded(last.Outcome) || (last.StatusCode >= 200 && last.StatusCode < 300) {
			return nil
		}
	}
	for i := len(attempts) - 1; i >= 0; i-- {
		att := attempts[i]
		if isRetrySucceeded(att.Outcome) {
			continue
		}
		if att.StatusCode > 0 || strings.TrimSpace(att.ErrorClass) != "" {
			return &att
		}
	}
	return nil
}

func isRetrySucceeded(outcome string) bool {
	switch strings.ToLower(strings.TrimSpace(outcome)) {
	case "succeeded", "success", "ok":
		return true
	default:
		return false
	}
}

func interestingFailureLines(text string) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var out []string
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if subtaskErrorLineRE.MatchString(line) || llmCompletionErrorRE.MatchString(line) {
			out = append(out, stripOCRLogPrefix(line))
			continue
		}
		if strings.HasPrefix(strings.ToLower(line), "error:") {
			out = append(out, line)
		}
	}
	return out
}

func stripOCRLogPrefix(line string) string {
	if i := strings.Index(line, "]"); i >= 0 && strings.Contains(line[:i+1], "[ocr]") {
		return strings.TrimSpace(line[i+1:])
	}
	return line
}

// HasBudgetGuardrailSignal reports provider billing guardrail failures from OCR JSON fields or text.
// summary.budget_exceeded (token budget) is intentionally excluded; pass empty Result for text-only checks.
func HasBudgetGuardrailSignal(r Result, text string) bool {
	if strings.TrimSpace(text) != "" && budgetGuardrailTextRE.MatchString(text) {
		return true
	}
	for _, w := range r.Warnings.Actionable() {
		if budgetGuardrailTextRE.MatchString(w.Message) {
			return true
		}
	}
	for _, item := range r.Manifest.Coverage.Failed {
		if budgetGuardrailTextRE.MatchString(item.Reason) ||
			strings.EqualFold(strings.TrimSpace(item.Classification), "billing") {
			return true
		}
	}
	for _, req := range r.RetryReport.Requests {
		if isRetrySucceeded(req.Outcome) {
			continue
		}
		if att := lastFailedAttempt(req.Attempts); att != nil && att.StatusCode == 402 {
			return true
		}
	}
	return false
}

// FirstFailedHTTPStatus returns the first non-recovered failing HTTP status from retry_report.
func FirstFailedHTTPStatus(rep RetryReport) int {
	for _, req := range rep.Requests {
		if isRetrySucceeded(req.Outcome) {
			continue
		}
		if n := len(req.Attempts); n > 0 {
			last := req.Attempts[n-1]
			if isRetrySucceeded(last.Outcome) || (last.StatusCode >= 200 && last.StatusCode < 300) {
				continue
			}
		}
		if att := lastFailedAttempt(req.Attempts); att != nil && att.StatusCode > 0 {
			return att.StatusCode
		}
	}
	return 0
}

// AugmentReviewErrorMessage appends FailureDetailLines not already contained in base.
func AugmentReviewErrorMessage(base string, r Result) string {
	return augmentReviewErrorMessage(base, r, true)
}

// AugmentReviewErrorMessageWithoutManifestFailed is for UIs that render manifest
// failed items separately (e.g. localized per-file reasons).
func AugmentReviewErrorMessageWithoutManifestFailed(base string, r Result) string {
	return augmentReviewErrorMessage(base, r, false)
}

func augmentReviewErrorMessage(base string, r Result, includeManifestFailed bool) string {
	base = strings.TrimSpace(base)
	details := failureDetailLines(r, base, includeManifestFailed)
	if len(details) == 0 {
		return base
	}
	lowerBase := strings.ToLower(base)
	var extra []string
	for _, d := range details {
		if strings.Contains(lowerBase, strings.ToLower(d)) {
			continue
		}
		extra = append(extra, d)
	}
	if len(extra) == 0 {
		return base
	}
	if base == "" {
		return strings.Join(extra, "\n")
	}
	return base + "\n" + strings.Join(extra, "\n")
}