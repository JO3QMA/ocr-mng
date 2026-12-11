// Seed data for P0 UI screenshots (local demo only).
package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jo3qma/ocr-mng/internal/store"
)

func main() {
	dataDir := os.Getenv("RM_DATA_DIR")
	if dataDir == "" {
		dataDir = "/tmp/rm-p0-demo"
	}
	key := os.Getenv("RM_ENCRYPTION_KEY")
	if len(key) < 32 {
		key = "01234567890123456789012345678901"
	}
	_ = os.MkdirAll(dataDir, 0o755)
	dbPath := filepath.Join(dataDir, "review-manager.db")
	_ = os.Remove(dbPath)
	st, err := store.Open(dbPath, []byte(key))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer func() { _ = st.Close() }()
	ctx := context.Background()

	hostID, err := st.CreateGitHost(ctx, store.GitHost{
		Name: "demo-github", Kind: "github",
		APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com",
	}, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, "host:", err)
		os.Exit(1)
	}
	repoID, err := st.CreateRepo(ctx, store.Repo{
		GitHostID: hostID, Owner: "acme", Name: "widget",
		DefaultBranch: "main", TriggerLabel: "needs-review", CommentMode: "inline", Enabled: true,
	}, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, "repo:", err)
		os.Exit(1)
	}
	provID, err := st.CreateLLMProvider(ctx, store.LLMProvider{
		Name: "Anthropic Demo", ProviderKey: "anthropic", Kind: "builtin", Enabled: true,
	}, "")
	if err != nil {
		fmt.Fprintln(os.Stderr, "llm:", err)
		os.Exit(1)
	}
	modelID, err := st.CreateLLMProviderModel(ctx, store.LLMProviderModel{
		ProviderID: provID, ModelName: "claude-sonnet-4-6", Enabled: true,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "model:", err)
		os.Exit(1)
	}
	gs, err := st.GetGlobalSettings(ctx)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	gs.UILanguage = "ja"
	gs.ReviewLanguage = "Japanese"
	gs.PollIntervalSeconds = 120
	gs.MinPollIntervalSeconds = 60
	gs.MaxConcurrentReviews = 2
	gs.ReviewRunRetentionDays = 30
	gs.DefaultLLMRotation = []store.LLMPair{{ProviderID: provID, ModelID: modelID}}
	if err := st.SaveGlobalSettings(ctx, gs); err != nil {
		fmt.Fprintln(os.Stderr, "settings:", err)
		os.Exit(1)
	}

	jst := time.FixedZone("JST", 9*3600)
	morning := time.Date(2026, 12, 11, 7, 5, 0, 0, jst)
	finished := morning.Add(12 * time.Minute)

	var runIDs []int64
	seedRun := func(status, trigger string, pr int, started, done *time.Time, errMsg string) {
		run := store.ReviewRun{
			RepoID: repoID, PRNumber: pr, HeadSHA: fmt.Sprintf("deadbeef%04d", pr), BaseRef: "main",
			Status: status, TriggerKind: trigger,
			LLMProviderName: "Anthropic Demo", LLMModelName: "claude-sonnet-4-6",
			StartedAt: started, FinishedAt: done, ErrorMessage: errMsg,
		}
		id, err := st.CreateReviewRun(ctx, run)
		if err != nil {
			fmt.Fprintf(os.Stderr, "run %s: %v\n", status, err)
			os.Exit(1)
		}
		run.ID = id
		if err := st.UpdateReviewRun(ctx, run); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		runIDs = append(runIDs, id)
	}

	seedRun("pending", "label", 101, nil, nil, "")
	seedRun("running", "manual", 102, &morning, nil, "")
	seedRun("success", "label", 103, &morning, &finished, "")
	seedRun("failed", "manual", 104, &morning, &finished, "ocr exited 1")

	fmt.Printf("seeded %s host=%d repo=%d provider=%d runs=%v\n", dbPath, hostID, repoID, provID, runIDs)
}