package web

import (
	"time"

	"github.com/jo3qma/ocr-mng/internal/store"
)

type llmAPIModelRow struct {
	ID        int64
	ModelName string
	Enabled   bool
	ShowNew   bool
}

func llmAPIModelRows(models []store.LLMProviderModel, now time.Time) []llmAPIModelRow {
	out := make([]llmAPIModelRow, 0, len(models))
	for _, m := range models {
		out = append(out, llmAPIModelRow{
			ID:        m.ID,
			ModelName: m.ModelName,
			Enabled:   m.Enabled,
			ShowNew:   store.LLMProviderModelShowsNewBadge(m, now),
		})
	}
	return out
}
