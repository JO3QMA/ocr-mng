package gitwork_test

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/jo3qma/ocr-mng/internal/gitwork"
)

func TestCleanupRegisteredRepoData_paths(t *testing.T) {
	root := t.TempDir()
	repoID := int64(42)
	mirror := filepath.Join(root, "mirrors", strconv.FormatInt(repoID, 10))
	if err := os.MkdirAll(mirror, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mirror, "HEAD"), []byte("ref"), 0o644); err != nil {
		t.Fatal(err)
	}
	wt := filepath.Join(root, "worktrees", "42-deadbeef")
	if err := os.MkdirAll(wt, 0o755); err != nil {
		t.Fatal(err)
	}
	ocrFile := filepath.Join(root, "ocr-output", "run-9.json")
	if err := os.MkdirAll(filepath.Dir(ocrFile), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(ocrFile, []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}
	home := filepath.Join(root, "ocr-home", "run-9")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}

	err := gitwork.CleanupRegisteredRepoData(root, gitwork.RepoFileCleanup{
		RepoID: repoID, RunIDs: []int64{9}, OCRPaths: []string{ocrFile},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{mirror, wt, ocrFile, home} {
		if _, err := os.Stat(p); !os.IsNotExist(err) {
			t.Fatalf("expected removed %s", p)
		}
	}
}

func TestCleanupRegisteredRepoData_rejectsTraversal(t *testing.T) {
	root := t.TempDir()
	outside := filepath.Join(t.TempDir(), "evil")
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	err := gitwork.CleanupRegisteredRepoData(root, gitwork.RepoFileCleanup{
		RepoID: 1, OCRPaths: []string{outside},
	})
	if err == nil {
		t.Fatal("expected error for path outside data dir")
	}
}