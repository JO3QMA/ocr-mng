package gitwork

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// RepoFileCleanup lists filesystem paths to remove after a Registered Repo is deleted from the DB.
type RepoFileCleanup struct {
	RepoID       int64
	OCRPaths     []string
	RunIDs       []int64
}

// CleanupRegisteredRepoData removes mirror, worktrees, OCR outputs, and per-run OCR homes under dataDir.
// Returns a combined error if any step fails; paths are validated to stay inside dataDir.
func CleanupRegisteredRepoData(dataDir string, spec RepoFileCleanup) error {
	absData, err := filepath.Abs(dataDir)
	if err != nil {
		return err
	}
	var errs []error
	mirror := filepath.Join("mirrors", strconv.FormatInt(spec.RepoID, 10))
	if err := removePathUnder(absData, mirror); err != nil && !os.IsNotExist(err) {
		errs = append(errs, fmt.Errorf("mirror: %w", err))
	}
	worktreesRoot := filepath.Join(absData, "worktrees")
	if entries, err := os.ReadDir(worktreesRoot); err == nil {
		prefix := strconv.FormatInt(spec.RepoID, 10) + "-"
		for _, ent := range entries {
			if !ent.IsDir() || !strings.HasPrefix(ent.Name(), prefix) {
				continue
			}
			if err := removePathUnder(absData, filepath.Join("worktrees", ent.Name())); err != nil && !os.IsNotExist(err) {
				errs = append(errs, fmt.Errorf("worktree %s: %w", ent.Name(), err))
			}
		}
	}
	for _, p := range spec.OCRPaths {
		if p == "" {
			continue
		}
		if err := removeExistingFileUnder(absData, p); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("ocr output: %w", err))
		}
	}
	for _, id := range spec.RunIDs {
		rel := filepath.Join("ocr-home", fmt.Sprintf("run-%d", id))
		if err := removePathUnder(absData, rel); err != nil && !os.IsNotExist(err) {
			errs = append(errs, fmt.Errorf("ocr home %d: %w", id, err))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	return errors.Join(errs...)
}

func removePathUnder(dataDir, relative string) error {
	target, err := pathInside(dataDir, relative)
	if err != nil {
		return err
	}
	return os.RemoveAll(target)
}

func removeExistingFileUnder(dataDir, absOrRel string) error {
	p := absOrRel
	if !filepath.IsAbs(p) {
		var err error
		p, err = pathInside(dataDir, p)
		if err != nil {
			return err
		}
	} else {
		absData, err := filepath.Abs(dataDir)
		if err != nil {
			return err
		}
		absP, err := filepath.Abs(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(absData, absP)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return fmt.Errorf("path outside data dir")
		}
		p = absP
	}
	return os.RemoveAll(p)
}

func pathInside(dataDir, relative string) (string, error) {
	absData, err := filepath.Abs(dataDir)
	if err != nil {
		return "", err
	}
	clean := filepath.Clean(relative)
	if filepath.IsAbs(clean) {
		return "", fmt.Errorf("absolute paths not allowed")
	}
	target := filepath.Join(absData, clean)
	absTarget, err := filepath.Abs(target)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(absData, absTarget)
	if err != nil {
		return "", err
	}
	if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("path outside data dir")
	}
	return absTarget, nil
}
