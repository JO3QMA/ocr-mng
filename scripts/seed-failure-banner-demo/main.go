// Seed demo data for failure-banner UI screenshots (local only).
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
		dataDir = "./data"
	}
	key := os.Getenv("RM_ENCRYPTION_KEY")
	if len(key) < 32 {
		key = "01234567890123456789012345678901"
	}
	ctx := context.Background()
	st, err := store.Open(filepath.Join(dataDir, "review-manager.db"), []byte(key))
	if err != nil {
		fatal(err)
	}
	defer func() { _ = st.Close() }()

	ocrDir := filepath.Join(dataDir, "ocr-output")
	if err := os.MkdirAll(ocrDir, 0o755); err != nil {
		fatal(err)
	}

	hosts, _ := st.ListGitHosts(ctx)
	var hostID int64
	if len(hosts) > 0 {
		hostID = hosts[0].ID
	} else {
		hostID, err = st.CreateGitHost(ctx, store.GitHost{
			Name: "demo-github", Kind: "github",
			APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com",
		}, "")
		if err != nil {
			fatal(err)
		}
	}

	repos, _ := st.ListRepos(ctx)
	var repoID int64
	if len(repos) > 0 {
		repoID = repos[0].ID
	} else {
		repoID, err = st.CreateRepo(ctx, store.Repo{
			GitHostID: hostID, Owner: "acme", Name: "ocr-mng",
			DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true,
		}, "")
		if err != nil {
			fatal(err)
		}
	}

	now := time.Now().UTC()
	type spec struct {
		pr    int
		status, errMsg, ocrJSON string
	}
	specs := []spec{
		{
			pr: 901, status: "failed",
			errMsg: "ocr review completed with 2 warning(s)",
			ocrJSON: `{
			  "status":"failed",
			  "summary":{"files_reviewed":12,"comments":0,"elapsed":"8m12s"},
			  "warnings":[
			    {"type":"review_round_failed","message":"round 2: LLM completion error: caller deadline exceeded: context deadline exceeded","file":"internal/web/server.go"}
			  ]
			}`,
		},
		{
			pr: 902, status: "failed",
			errMsg: `ocr review completed with status "partial"`,
			ocrJSON: `{
			  "status":"partial",
			  "message":"Review partially complete: 1 finding(s); 18 of 20 selected item(s) failed.",
			  "llm":{"provider":"OpenCode-Go-openai","model":"deepseek-v4.1-flash"},
			  "summary":{"files_reviewed":20,"comments":1,"elapsed":"3m56s"},
			  "manifest":{"terminal_state":"partial","coverage":{"selected":20,"completed":2,"failed":[{"path":"a.go","classification":"provider"}]}},
			  "retry_report":{"failed_requests":24,"requests":[{"attempts":[{"outcome":"error","error_class":"provider","failure_phase":"http","status_code":503}]}]},
			  "comments":[{"path":"main.go","content":"note","start_line":1}]
			}`,
		},
		{
			pr: 903, status: "failed",
			errMsg: "llm: no enabled model for provider",
			ocrJSON: `{"status":"success","summary":{"files_reviewed":1,"comments":0},"comments":[]}`,
		},
	}

	for i, sp := range specs {
		id, err := st.CreateReviewRun(ctx, store.ReviewRun{
			RepoID: repoID, PRNumber: sp.pr, HeadSHA: fmt.Sprintf("sha%03d", i+1), BaseRef: "main",
			Status: "failed", TriggerKind: "manual",
		})
		if err != nil {
			fatal(err)
		}
		ocrPath := filepath.Join(ocrDir, fmt.Sprintf("run-%d.json", id))
		if err := os.WriteFile(ocrPath, []byte(sp.ocrJSON), 0o644); err != nil {
			fatal(err)
		}
		started := now.Add(-5 * time.Minute)
		if err := st.UpdateReviewRun(ctx, store.ReviewRun{
			ID: id, RepoID: repoID, PRNumber: sp.pr, HeadSHA: fmt.Sprintf("sha%03d", i+1), BaseRef: "main",
			Status: sp.status, TriggerKind: "manual", ErrorMessage: sp.errMsg, OCROutputPath: ocrPath,
			LLMProviderName: "Demo", LLMModelName: "demo-model",
			StartedAt: &started, FinishedAt: &now,
		}); err != nil {
			fatal(err)
		}
		fmt.Printf("seeded run %d pr #%d\n", id, sp.pr)
	}

	// Legacy success+partial run for warning banner detail screenshot
	partialSuccess := `{
	  "status":"partial",
	  "llm":{"provider":"OpenCode-Go-openai"},
	  "manifest":{"terminal_state":"partial","coverage":{"selected":10,"completed":8}},
	  "retry_report":{"requests":[{"attempts":[{"status_code":503,"error_class":"provider"}]}]}
	}`
	id, err := st.CreateReviewRun(ctx, store.ReviewRun{
		RepoID: repoID, PRNumber: 904, HeadSHA: "sha904", BaseRef: "main",
		Status: "success", TriggerKind: "manual",
	})
	if err != nil {
		fatal(err)
	}
	ocrPath := filepath.Join(ocrDir, fmt.Sprintf("run-%d.json", id))
	if err := os.WriteFile(ocrPath, []byte(partialSuccess), 0o644); err != nil {
		fatal(err)
	}
	partialStart := now.Add(-3 * time.Minute)
	if err := st.UpdateReviewRun(ctx, store.ReviewRun{
		ID: id, RepoID: repoID, PRNumber: 904, HeadSHA: "sha904", BaseRef: "main",
		Status: "success", TriggerKind: "manual", OCROutputPath: ocrPath,
		StartedAt: &partialStart, FinishedAt: &now,
	}); err != nil {
		fatal(err)
	}
	fmt.Printf("seeded partial-success run %d pr #904\n", id)
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}