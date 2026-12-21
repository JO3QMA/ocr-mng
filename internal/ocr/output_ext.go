package ocr

import (
	"encoding/json"
	"strings"
)

// WarningTypeReviewRoundFailed is OCR's warning when a review round could not finish.
const WarningTypeReviewRoundFailed = "review_round_failed"

// LLMRef names the provider and model used for a review run.
type LLMRef struct {
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

// ManifestFailedItem is one file that did not complete review in OCR manifest coverage.
type ManifestFailedItem struct {
	Path           string `json:"path"`
	Classification string `json:"classification"`
	Reason         string `json:"reason"`
}

// ManifestCoverage counts selected, completed, and failed review targets.
// OCR v1.14+ may emit selected/completed as item arrays (ocr.run-manifest/v1); counts are derived via len.
type ManifestCoverage struct {
	Selected  int                  `json:"selected"`
	Completed int                  `json:"completed"`
	Failed    []ManifestFailedItem `json:"failed"`
}

func (c *ManifestCoverage) UnmarshalJSON(data []byte) error {
	var aux struct {
		Selected  json.RawMessage      `json:"selected"`
		Completed json.RawMessage      `json:"completed"`
		Failed    []ManifestFailedItem `json:"failed"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	var err error
	if c.Selected, err = unmarshalCoverageCount(aux.Selected); err != nil {
		return err
	}
	if c.Completed, err = unmarshalCoverageCount(aux.Completed); err != nil {
		return err
	}
	c.Failed = aux.Failed
	return nil
}

func unmarshalCoverageCount(raw json.RawMessage) (int, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return 0, nil
	}
	var n int
	if err := json.Unmarshal(raw, &n); err == nil {
		return n, nil
	}
	var items []json.RawMessage
	if err := json.Unmarshal(raw, &items); err != nil {
		return 0, err
	}
	return len(items), nil
}

// Manifest describes terminal OCR coverage (v1.14+ JSON).
type Manifest struct {
	TerminalState string           `json:"terminal_state"`
	Coverage      ManifestCoverage `json:"coverage"`
}

// RetryAttempt is one HTTP or provider attempt for a subtask.
type RetryAttempt struct {
	Outcome      string `json:"outcome"`
	ErrorClass   string `json:"error_class"`
	FailurePhase string `json:"failure_phase"`
	StatusCode   int    `json:"status_code"`
}

// RetryRequest groups retry attempts for one file/task.
type RetryRequest struct {
	FilePath string         `json:"file_path"`
	TaskType string         `json:"task_type"`
	Outcome  string         `json:"outcome"`
	Attempts []RetryAttempt `json:"attempts"`
}

// RetryReport summarizes provider retries from OCR output.
type RetryReport struct {
	FailedRequests int            `json:"failed_requests"`
	Requests       []RetryRequest `json:"requests"`
}

// IsPartialTerminal reports partial completion in status or manifest.
func (r Result) IsPartialTerminal() bool {
	if strings.TrimSpace(r.Status) == "partial" {
		return true
	}
	return strings.TrimSpace(r.Manifest.TerminalState) == "partial"
}

// CoverageFailureCounts returns failed and total selected item counts from manifest coverage.
// ok is true only when failed is at least 1 (no failure count is not reported as success).
func (r Result) CoverageFailureCounts() (failed, total int, ok bool) {
	c := r.Manifest.Coverage
	if c.Selected <= 0 {
		return 0, 0, false
	}
	total = c.Selected
	if c.Completed <= 0 && len(c.Failed) > 0 {
		failed = len(c.Failed)
	} else {
		failed = c.Selected - c.Completed
		if failed <= 0 && len(c.Failed) > 0 {
			failed = len(c.Failed)
		}
	}
	if failed <= 0 {
		return 0, 0, false
	}
	if failed > total {
		failed = total
	}
	return failed, total, true
}

// ProviderLabel returns a short provider name for UI when present.
func (r Result) ProviderLabel() string {
	return strings.TrimSpace(r.LLM.Provider)
}