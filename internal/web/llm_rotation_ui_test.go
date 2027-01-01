package web

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/store"
	"github.com/jo3qma/ocr-mng/internal/web/i18n"
)

func TestBuildLLMRotationWidget(t *testing.T) {
	l := i18n.New("ja")
	opts := []llmPairOption{
		{Value: "1:2", Label: "A / m1"},
		{Value: "3:4", Label: "B / m2"},
	}
	w := buildLLMRotationWidget(l, "llm_pairs", false, opts, []store.LLMPair{{ProviderID: 1, ModelID: 2}})
	if w.FieldName != "llm_pairs" || w.RequireMin || len(w.Rows) != 1 || w.Rows[0].Value != "1:2" {
		t.Fatalf("widget: %#v", w)
	}
	if len(w.Options) != 2 || w.OptionCount != 2 || w.Labels.Add == "" {
		t.Fatalf("options/labels: %#v", w)
	}
}

func TestLLMPairOptionsForRow_hidesOtherRows(t *testing.T) {
	opts := []llmPairOption{
		{Value: "1:2", Label: "A / m1"},
		{Value: "3:4", Label: "B / m2"},
		{Value: "5:6", Label: "C / m3"},
	}
	values := []string{"1:2", "3:4"}
	row0 := llmPairOptionsForRow(opts, values, 0, "1:2")
	row1 := llmPairOptionsForRow(opts, values, 1, "3:4")
	if len(row0) != 2 {
		t.Fatalf("row0 opts: %#v", row0)
	}
	for _, o := range row0 {
		if o.Value == "3:4" {
			t.Fatal("row0 must not list pair chosen in row1")
		}
	}
	for _, o := range row1 {
		if o.Value == "1:2" {
			t.Fatal("row1 must not list pair chosen in row0")
		}
	}
}

func TestBuildLLMRotationWidget_requireMin(t *testing.T) {
	w := buildLLMRotationWidget(i18n.New("en"), "default_llm_pairs", true, nil, nil)
	if !w.RequireMin || w.Labels.RequireMin == "" {
		t.Fatalf("require min: %#v", w)
	}
}

func TestParseSettingsForm_emptyLLMRotation(t *testing.T) {
	form := url.Values{
		"poll_interval_seconds":     {"60"},
		"min_poll_interval_seconds": {"30"},
		"max_concurrent_reviews":    {"2"},
		"review_run_retention_days": {"30"},
		"ui_language":               {"ja"},
		"review_language":           {"Japanese"},
	}
	req := httptest.NewRequest(http.MethodPost, "/settings", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	_, err := parseSettingsForm(req)
	if err == nil || !strings.Contains(err.Error(), "cannot be empty") {
		t.Fatalf("expected empty rotation error, got %v", err)
	}
}
