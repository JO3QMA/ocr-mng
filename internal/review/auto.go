package review

import (
	"context"
	"crypto/sha256"
	"fmt"
	"strings"

	"github.com/jo3qma/ocr-mng/internal/githost"
	"github.com/jo3qma/ocr-mng/internal/ocr"
	"github.com/jo3qma/ocr-mng/internal/store"
)

func filterNew(comments []ocr.Comment, previous []string) ([]ocr.Comment, []string) {
	seen := make(map[string]bool, len(previous))
	for _, id := range previous {
		seen[id] = true
	}
	var fresh []ocr.Comment
	for _, c := range comments {
		// Use both the location and the finding, so two different issues on the same line survive.
		norm := strings.Join(strings.Fields(c.Content), " ")
		anchor := strings.TrimSpace(c.ExistingCode)
		if anchor == "" {
			anchor = fmt.Sprint(c.StartLine, "-", c.EndLine)
		}
		key := fmt.Sprintf("%x", sha256.Sum256([]byte(strings.Join([]string{c.FilePath, anchor, c.Category, norm}, "\x00"))))
		if !seen[key] {
			fresh = append(fresh, c)
			previous = append(previous, key)
			seen[key] = true
		}
	}
	return fresh, previous
}

func autoReviewKindLabel(lang string, incremental bool) string {
	if lang == "Japanese" {
		if incremental {
			return "差分レビュー"
		}
		return "完全レビュー"
	}
	if incremental {
		return "Incremental review"
	}
	return "Full review"
}

func autoNoNewIssuesMessage(lang string) string {
	if lang == "Japanese" {
		return "今回のレビュー範囲では新しい指摘はありません。"
	}
	return "No new issues in this review scope."
}

func (e *Engine) publishAuto(ctx context.Context, client *githost.Client, pat string, repo store.RepoView, run *store.ReviewRun, state store.AutoState, from string, result ocr.Result, lang string) error {
	latest, err := client.GetPullRequest(ctx, pat, repo.Owner, repo.Name, run.PRNumber)
	if err != nil {
		return err
	}
	if latest.HeadSHA != run.HeadSHA || (latest.BaseRef != "" && latest.BaseRef != run.BaseRef) {
		return fmt.Errorf("PR changed during review; skipped stale comment")
	}
	current, err := e.store.GetRepo(ctx, repo.ID)
	if err != nil {
		return err
	}
	if !current.Enabled || current.TriggerLabel != store.AutoTrigger || current.Owner != repo.Owner || current.Name != repo.Name || current.GitHostID != repo.GitHostID {
		return fmt.Errorf("repository configuration changed or disabled")
	}
	original := len(result.Comments)
	incremental := from == state.Head && state.Head != ""
	fresh, keys := filterNew(result.Comments, state.Published)
	result.Comments = fresh
	if original == 0 || len(fresh) > 0 {
		if len(fresh) == 0 && result.Summary.FilesReviewed != nil && *result.Summary.FilesReviewed > 0 {
			result.Message = autoNoNewIssuesMessage(lang)
		}
		body := AsSingleComment(result, CommentFormat{Lang: lang, HostKind: repo.HostKind})
		body += fmt.Sprintf("\n\n%s · `%.10s` → `%.10s`", autoReviewKindLabel(lang, incremental), from, run.HeadSHA)
		run.CommentURL, err = client.CreateIssueComment(ctx, pat, repo.Owner, repo.Name, run.PRNumber, body)
		if err != nil {
			return err
		}
	}
	return e.store.SaveAutoSuccess(ctx, *run, keys)
}