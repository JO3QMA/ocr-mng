package web

import (
	"testing"
	"time"

	"github.com/jo3qma/ocr-mng/internal/store"
)

func TestLLMAPIModelRows_newBadgeExpiry(t *testing.T) {
	created := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	models := []store.LLMProviderModel{{
		ID: 1, ModelName: "m", IsNew: true, CreatedAt: created,
	}}
	rows := llmAPIModelRows(models, created.Add(29*24*time.Hour))
	if len(rows) != 1 || !rows[0].ShowNew {
		t.Fatalf("ShowNew=%v", rows[0].ShowNew)
	}
	rows = llmAPIModelRows(models, created.Add(30*24*time.Hour))
	if rows[0].ShowNew {
		t.Fatal("expected ShowNew false at 30 days")
	}
}
