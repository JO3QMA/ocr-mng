package store

import (
	"testing"
	"time"
)

func TestLLMProviderModelShowsNewBadge(t *testing.T) {
	created := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	base := LLMProviderModel{IsNew: true, CreatedAt: created}

	t.Run("within_30_days", func(t *testing.T) {
		now := created.Add(29*24*time.Hour + 23*time.Hour)
		if !LLMProviderModelShowsNewBadge(base, now) {
			t.Fatal("expected NEW within 30 days")
		}
	})

	t.Run("at_30_days", func(t *testing.T) {
		now := created.Add(30 * 24 * time.Hour)
		if LLMProviderModelShowsNewBadge(base, now) {
			t.Fatal("expected no NEW at exactly 30 days")
		}
	})

	t.Run("over_30_days", func(t *testing.T) {
		now := created.Add(30*24*time.Hour + time.Second)
		if LLMProviderModelShowsNewBadge(base, now) {
			t.Fatal("expected no NEW after 30 days")
		}
	})

	t.Run("is_new_false", func(t *testing.T) {
		m := base
		m.IsNew = false
		now := created.Add(time.Hour)
		if LLMProviderModelShowsNewBadge(m, now) {
			t.Fatal("expected no NEW when IsNew is false")
		}
	})
}

func TestLLMProviderModelShowsNewBadge_staleIsNewInDB(t *testing.T) {
	st, err := Open(t.TempDir()+"/rm.db", []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := t.Context()

	pid, err := st.CreateLLMProvider(ctx, LLMProvider{
		Name: "P", ProviderKey: "openai", Kind: "custom",
		APIBaseURL: "https://example.com/v1", Protocol: "openai", Enabled: true,
	}, "sk")
	if err != nil {
		t.Fatal(err)
	}
	mid, err := st.CreateLLMProviderModel(ctx, LLMProviderModel{
		ProviderID: pid, ModelName: "gpt-4", Enabled: false,
	})
	if err != nil {
		t.Fatal(err)
	}
	old := time.Now().UTC().Add(-31 * 24 * time.Hour).Format(time.RFC3339)
	if _, err := st.db.ExecContext(ctx, `
		UPDATE llm_provider_models SET source=?, is_new=1, created_at=?, updated_at=?
		WHERE id=?`, ModelSourceAPI, old, old, mid); err != nil {
		t.Fatal(err)
	}
	m, err := st.GetLLMProviderModel(ctx, mid)
	if err != nil {
		t.Fatal(err)
	}
	if !m.IsNew {
		t.Fatal("expected is_new still true in DB")
	}
	if LLMProviderModelShowsNewBadge(m, time.Now().UTC()) {
		t.Fatal("expected UI to hide NEW for 31-day-old model")
	}
}
