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
	CategoryReviewTimeout       Category = "review_timeout"
	CategoryBudgetGuardrail     Category = "budget_guardrail"
	CategoryProviderUnavailable Category = "provider_unavailable"
	CategoryReviewIncomplete    Category = "review_incomplete"
	CategoryUnknown             Category = "unknown"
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

var (
	selectedItemsMessageRE = regexp.MustCompile(`(?i)(\d+)\s+of\s+(\d+)\s+selected item`)
	warningHTTP503RE = regexp.MustCompile(`(?i)(?:service unavailable|\bhttp[:\s]+503\b|\bstatus(?:\s+code)?[:\s]*503\b)`)
)

// ClassifyReviewRunFailure maps OCR output and ErrorMessage to a failure category.
// Match order is fixed: review_timeout, budget_guardrail, provider_unavailable, review_incomplete, then unknown.
func ClassifyReviewRunFailure(in Input) Classification {
	ev := gatherEvidence(in)
	if isReviewTimeout(in.Result) || reviewTimeoutInError(in.ErrorMessage) {
		return Classification{Category: CategoryReviewTimeout, Evidence: ev}
	}
	if isBudgetGuardrail(in.Result, in.ErrorMessage) {
		return Classification{Category: CategoryBudgetGuardrail, Evidence: ev}
	}
	if isProviderUnavailable(in.Result) || providerUnavailableInError(in.ErrorMessage, in.Result) {
		return Classification{Category: CategoryProviderUnavailable, Evidence: ev}
	}
	if isReviewIncomplete(in.Result) {
		return Classification{Category: CategoryReviewIncomplete, Evidence: ev}
	}
	return Classification{Category: CategoryUnknown, Evidence: ev}
}

func isReviewIncomplete(r ocr.Result) bool {
	if !r.IsPartialTerminal() {
		return false
	}
	return ocr.ToolLoopMajorityInManifest(r.Manifest)
}

func gatherEvidence(in Input) Evidence {
	ev := Evidence{
		Provider:     in.Result.ProviderLabel(),
		Model:        strings.TrimSpace(in.Result.LLM.Model),
		Elapsed:      strings.TrimSpace(in.Result.Summary.Elapsed),
		WarningLines: actionableWarningLines(in.Result.Warnings),
	}
	if failed, total, ok := in.Result.CoverageFailureCounts(); ok && failed > 0 && failed <= total {
		ev.FailedItems, ev.TotalItems = failed, total
	} else if f, t, ok := parseMessageCoverage(in.Result.Message); ok && f > 0 {
		ev.FailedItems, ev.TotalItems = f, t
	}
	if ev.HTTPStatus == 0 {
		ev.HTTPStatus = firstProviderHTTPStatus(in.Result.RetryReport)
	}
	if ev.HTTPStatus == 0 {
		ev.HTTPStatus = ocr.FirstFailedHTTPStatus(in.Result.RetryReport)
	}
	return ev
}

func isBudgetGuardrail(r ocr.Result, errMsg string) bool {
	if isProviderUnavailable(r) || ocrCompletedWithoutPartial(r) {
		return false
	}
	if ocr.HasBudgetGuardrailSignal(r, "") {
		return true
	}
	msg := strings.ToLower(strings.TrimSpace(errMsg))
	if !isOCRErrorMessage(msg) {
		return false
	}
	return ocr.HasBudgetGuardrailSignal(ocr.Result{}, errMsg)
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

func reviewTimeoutInError(errMsg string) bool {
	msg := strings.ToLower(strings.TrimSpace(errMsg))
	if msg == "" {
		return false
	}
	if !isOCRErrorMessage(msg) {
		return false
	}
	return strings.Contains(msg, "deadline exceeded") ||
		strings.Contains(msg, "llm request timeout")
}

func providerUnavailableInError(errMsg string, r ocr.Result) bool {
	msg := strings.TrimSpace(errMsg)
	if msg == "" {
		return false
	}
	if isProviderUnavailable(r) {
		return false
	}
	if ocrCompletedWithoutPartial(r) {
		return false
	}
	if !isOCRErrorMessage(strings.ToLower(msg)) {
		return false
	}
	return warningHTTP503RE.MatchString(msg)
}

func isOCRErrorMessage(lowerMsg string) bool {
	return strings.Contains(lowerMsg, "ocr review") || strings.HasPrefix(lowerMsg, "llm:")
}

func ocrCompletedWithoutPartial(r ocr.Result) bool {
	return strings.TrimSpace(r.Status) == "success" && !r.IsPartialTerminal() && len(r.Warnings.Actionable()) == 0
}

func isReviewTimeout(r ocr.Result) bool {
	for _, w := range r.Warnings.Actionable() {
		if isTimeoutWarning(w) {
			return true
		}
	}
	return false
}

func isTimeoutWarning(w ocr.Warning) bool {
	typ := strings.TrimSpace(w.Type)
	if typ != "" && typ != ocr.WarningTypeReviewRoundFailed && typ != "subtask_error" {
		return false
	}
	msg := strings.ToLower(strings.TrimSpace(w.Message))
	if msg == "" {
		return false
	}
	return strings.Contains(msg, "deadline exceeded") ||
		strings.Contains(msg, "llm request timeout")
}

func isProviderUnavailable(r ocr.Result) bool {
	if has503InWarnings(r.Warnings) {
		return true
	}
	if !ocrCompletedWithoutPartial(r) && hasProviderHTTP503(r.RetryReport) {
		return true
	}
	if !r.IsPartialTerminal() {
		return false
	}
	return providerMajorityInManifest(r.Manifest)
}

func has503InWarnings(w ocr.Warnings) bool {
	for _, warn := range w.Actionable() {
		typ := strings.TrimSpace(warn.Type)
		if typ != "" && typ != "subtask_error" {
			continue
		}
		if warningHTTP503RE.MatchString(warn.Message) {
			return true
		}
	}
	return false
}

func hasProviderHTTP503(rep ocr.RetryReport) bool {
	return firstProviderHTTPStatus(rep) == 503
}

func isRetrySucceeded(outcome string) bool {
	switch strings.ToLower(strings.TrimSpace(outcome)) {
	case "succeeded", "success", "ok":
		return true
	default:
		return false
	}
}

func firstProviderHTTPStatus(rep ocr.RetryReport) int {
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
	if t <= 0 || f <= 0 || f > t {
		return 0, 0, false
	}
	return f, t, true
}