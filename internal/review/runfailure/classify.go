package runfailure

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

// Category identifies a known Review Run failure presentation.
type Category string

const (
	CategoryReviewTimeout         Category = "review_timeout"
	CategoryProviderUnavailable   Category = "provider_unavailable"
	CategoryUnknown               Category = "unknown"
)

// Input is the data used to classify a Review Run failure for display.
type Input struct {
	Result       ocr.Result
	ErrorMessage string
}

// Evidence holds structured facts for user-facing copy and technical details.
type Evidence struct {
	FailedItems  int
	TotalItems   int
	Provider     string
	Model        string
	HTTPStatus   int
	Elapsed      string
	WarningLines []string
}

// Classification is the outcome of ClassifyReviewRunFailure.
type Classification struct {
	Category Category
	Evidence Evidence
}

var selectedItemsMessageRE = regexp.MustCompile(`(?i)(\d+)\s+of\s+(\d+)\s+selected item`)

// ClassifyReviewRunFailure maps OCR output and ErrorMessage to a failure category.
// Match order is fixed: review_timeout, then provider_unavailable, then unknown.
func ClassifyReviewRunFailure(in Input) Classification {
	ev := gatherEvidence(in)
	if isReviewTimeout(in.Result) {
		return Classification{Category: CategoryReviewTimeout, Evidence: ev}
	}
	if isProviderUnavailable(in.Result) {
		return Classification{Category: CategoryProviderUnavailable, Evidence: ev}
	}
	return Classification{Category: CategoryUnknown, Evidence: ev}
}

func gatherEvidence(in Input) Evidence {
	ev := Evidence{
		Provider:     in.Result.ProviderLabel(),
		Model:        strings.TrimSpace(in.Result.LLM.Model),
		Elapsed:      strings.TrimSpace(in.Result.Summary.Elapsed),
		WarningLines: actionableWarningLines(in.Result.Warnings),
	}
	if failed, total, ok := in.Result.CoverageFailureCounts(); ok {
		ev.FailedItems, ev.TotalItems = failed, total
	} else if f, t, ok := parseMessageCoverage(in.Result.Message); ok {
		ev.FailedItems, ev.TotalItems = f, t
	}
	if ev.HTTPStatus == 0 {
		ev.HTTPStatus = firstProviderHTTPStatus(in.Result.RetryReport)
	}
	return ev
}

func actionableWarningLines(w ocr.Warnings) []string {
	actionable := w.Actionable()
	out := make([]string, 0, len(actionable))
	for _, warn := range actionable {
		line := warn.Display()
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func isReviewTimeout(r ocr.Result) bool {
	for _, w := range r.Warnings.Actionable() {
		if !isTimeoutWarning(w) {
			continue
		}
		return true
	}
	return false
}

func isTimeoutWarning(w ocr.Warning) bool {
	if strings.TrimSpace(w.Type) != ocr.WarningTypeReviewRoundFailed {
		return false
	}
	msg := strings.ToLower(strings.TrimSpace(w.Message))
	if msg == "" {
		return false
	}
	return strings.Contains(msg, "deadline exceeded") ||
		strings.Contains(msg, "caller deadline exceeded") ||
		strings.Contains(msg, "llm request timeout")
}

func isProviderUnavailable(r ocr.Result) bool {
	if has503InWarnings(r.Warnings) {
		return true
	}
	if hasProviderHTTP503(r.RetryReport) {
		return true
	}
	if !r.IsPartialTerminal() {
		return false
	}
	if providerMajorityInManifest(r.Manifest) {
		return true
	}
	return len(r.Manifest.Coverage.Failed) > 0 && providerAnyInManifest(r.Manifest)
}

func has503InWarnings(w ocr.Warnings) bool {
	for _, warn := range w.Actionable() {
		typ := strings.TrimSpace(warn.Type)
		if typ != "" && typ != "subtask_error" {
			continue
		}
		msg := strings.ToLower(warn.Message)
		if strings.Contains(msg, "503") || strings.Contains(msg, "service unavailable") {
			return true
		}
	}
	return false
}

func hasProviderHTTP503(rep ocr.RetryReport) bool {
	return firstProviderHTTPStatus(rep) == 503
}

func firstProviderHTTPStatus(rep ocr.RetryReport) int {
	for _, req := range rep.Requests {
		for _, att := range req.Attempts {
			if att.StatusCode != 503 {
				continue
			}
			if strings.EqualFold(strings.TrimSpace(att.ErrorClass), "provider") || att.ErrorClass == "" {
				return 503
			}
		}
	}
	return 0
}

func providerMajorityInManifest(m ocr.Manifest) bool {
	failed := m.Coverage.Failed
	if len(failed) == 0 {
		return false
	}
	n := 0
	for _, item := range failed {
		if strings.EqualFold(strings.TrimSpace(item.Classification), "provider") {
			n++
		}
	}
	return n*2 >= len(failed)
}

func providerAnyInManifest(m ocr.Manifest) bool {
	for _, item := range m.Coverage.Failed {
		if strings.EqualFold(strings.TrimSpace(item.Classification), "provider") {
			return true
		}
	}
	return false
}

func parseMessageCoverage(message string) (failed, total int, ok bool) {
	m := selectedItemsMessageRE.FindStringSubmatch(message)
	if len(m) != 3 {
		return 0, 0, false
	}
	f, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, 0, false
	}
	t, err := strconv.Atoi(m[2])
	if err != nil {
		return 0, 0, false
	}
	if t <= 0 || f < 0 || f > t {
		return 0, 0, false
	}
	return f, t, true
}