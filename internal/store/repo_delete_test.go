package store_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/store"
)

func TestDeleteRegisteredRepo_cascade(t *testing.T) {
	st, err := store.Open(t.TempDir()+"/rm.db", []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()

	hostID, err := st.CreateGitHost(ctx, store.GitHost{
		Name: "gh", Kind: "github",
		APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com",
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	repoID, err := st.CreateRepo(ctx, store.Repo{
		GitHostID: hostID, Owner: "acme", Name: "app",
		DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true,
	}, "pat")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.SavePRSnapshot(ctx, store.PRSnapshot{RepoID: repoID, PRNumber: 1, HasTriggerLabel: true}); err != nil {
		t.Fatal(err)
	}
	runID, err := st.CreateReviewRun(ctx, store.ReviewRun{
		RepoID: repoID, PRNumber: 1, HeadSHA: "abc", BaseRef: "main",
		Status: "success", TriggerKind: "manual",
	})
	if err != nil {
		t.Fatal(err)
	}

	owner, name, files, err := st.DeleteRegisteredRepo(ctx, repoID)
	if err != nil {
		t.Fatal(err)
	}
	if owner != "acme" || name != "app" {
		t.Fatalf("names: %s/%s", owner, name)
	}
	if files.RepoID != repoID || len(files.RunIDs) != 1 || files.RunIDs[0] != runID {
		t.Fatalf("files: %+v", files)
	}
	if _, err := st.GetRepo(ctx, repoID); err == nil {
		t.Fatal("repo should be gone")
	}
	runs, err := st.ListReviewRuns(ctx, repoID, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 0 {
		t.Fatalf("runs left: %+v", runs)
	}
	repos, _ := st.ListRepos(ctx)
	if len(repos) != 0 {
		t.Fatalf("repos left: %+v", repos)
	}
}

func TestDeleteRegisteredRepo_refuseActive(t *testing.T) {
	st, err := store.Open(t.TempDir()+"/rm.db", []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()

	hostID, err := st.CreateGitHost(ctx, store.GitHost{
		Name: "gh", Kind: "github",
		APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com",
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	repoID, err := st.CreateRepo(ctx, store.Repo{
		GitHostID: hostID, Owner: "acme", Name: "app",
		DefaultBranch: "main", TriggerLabel: "review", CommentMode: "inline", Enabled: true,
	}, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.CreateReviewRun(ctx, store.ReviewRun{
		RepoID: repoID, PRNumber: 1, HeadSHA: "abc", BaseRef: "main",
		Status: "pending", TriggerKind: "label",
	}); err != nil {
		t.Fatal(err)
	}
	_, _, _, err = st.DeleteRegisteredRepo(ctx, repoID)
	if !errors.Is(err, store.ErrRepoHasActiveReviewRuns) {
		t.Fatalf("expected active err, got %v", err)
	}
	if repos, _ := st.ListRepos(ctx); len(repos) != 1 {
		t.Fatalf("repo should remain: %+v", repos)
	}
}

func TestHasActiveReviewRunForRepo(t *testing.T) {
	st, err := store.Open(t.TempDir()+"/rm.db", []byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	ctx := context.Background()
	hostID, _ := st.CreateGitHost(ctx, store.GitHost{
		Name: "gh", Kind: "github",
		APIBaseURL: "https://api.github.com", WebBaseURL: "https://github.com",
	}, "")
	repoID, _ := st.CreateRepo(ctx, store.Repo{
		GitHostID: hostID, Owner: "o", Name: "r",
		DefaultBranch: "main", TriggerLabel: "l", CommentMode: "inline", Enabled: true,
	}, "")
	active, err := st.HasActiveReviewRunForRepo(ctx, repoID)
	if err != nil || active {
		t.Fatalf("no runs: active=%v err=%v", active, err)
	}
	_, _ = st.CreateReviewRun(ctx, store.ReviewRun{
		RepoID: repoID, PRNumber: 1, HeadSHA: "a", BaseRef: "main",
		Status: "running", TriggerKind: "manual",
	})
	active, err = st.HasActiveReviewRunForRepo(ctx, repoID)
	if err != nil || !active {
		t.Fatalf("running: active=%v err=%v", active, err)
	}
}