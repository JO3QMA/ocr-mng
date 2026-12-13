package web

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"io"
	"os"
	"strings"

	"github.com/jo3qma/ocr-mng/internal/ocr"
	"github.com/jo3qma/ocr-mng/internal/web/i18n"
)

const maxOCROutputBytes = 10 << 20 // 10 MiB

type findingView struct {
	Category    string
	Severity    string
	ChipStyle   string
	ChipColor   string
	LineLabel   string
	ContentHTML template.HTML
}

type fileFindingsView struct {
	FilePath string
	Items    []findingView
}

type ocrResultView struct {
	HasParsedOutput bool
	FindingsByFile  []fileFindingsView
}

func severityChipAttrs(severity string) (style, color string) {
	switch strings.ToLower(strings.TrimSpace(severity)) {
	case "high":
		return "filled-2", "red"
	case "medium":
		return "filled-1", "yellow"
	case "low":
		return "outlined", "gray"
	default:
		return "outlined", "gray"
	}
}

func formatLineLabel(loc i18n.Localizer, start, end int) string {
	if start <= 0 {
		return ""
	}
	if end <= 0 || end == start {
		return fmt.Sprintf(loc.T("run_detail.line_single"), start)
	}
	return fmt.Sprintf(loc.T("run_detail.line_range"), start, end)
}

func filePathForComment(loc i18n.Localizer, path string, index int) string {
	path = strings.TrimSpace(path)
	if path != "" {
		return path
	}
	return fmt.Sprintf(loc.T("run_detail.unknown_file"), index+1)
}

func buildOCRResultView(loc i18n.Localizer, result *ocr.Result) ocrResultView {
	if result == nil {
		return ocrResultView{}
	}
	byFile := map[string][]findingView{}
	var order []string
	for i, c := range result.Comments {
		path := filePathForComment(loc, c.FilePath, i)
		if _, ok := byFile[path]; !ok {
			order = append(order, path)
		}
		st, col := severityChipAttrs(c.Severity)
		end := c.EndLine
		if end <= 0 {
			end = c.StartLine
		}
		byFile[path] = append(byFile[path], findingView{
			Category:    strings.TrimSpace(c.Category),
			Severity:    strings.TrimSpace(c.Severity),
			ChipStyle:   st,
			ChipColor:   col,
			LineLabel:   formatLineLabel(loc, c.StartLine, end),
			ContentHTML: template.HTML(html.EscapeString(strings.TrimSpace(c.Content))),
		})
	}
	out := make([]fileFindingsView, 0, len(order))
	for _, path := range order {
		out = append(out, fileFindingsView{FilePath: path, Items: byFile[path]})
	}
	return ocrResultView{HasParsedOutput: len(out) > 0, FindingsByFile: out}
}

func parseOCRRunOutput(b []byte) (summary ocr.Summary, result ocr.Result, parsed bool, rawJSON string) {
	if len(b) == 0 {
		return ocr.Summary{}, ocr.Result{}, false, ""
	}
	if err := json.Unmarshal(b, &result); err != nil {
		var pretty bytes.Buffer
		if json.Indent(&pretty, b, "", "  ") == nil {
			rawJSON = pretty.String()
		} else {
			rawJSON = string(b)
		}
		return ocr.Summary{}, ocr.Result{}, false, rawJSON
	}
	summary = result.Summary
	var buf bytes.Buffer
	if json.Indent(&buf, b, "", "  ") == nil {
		rawJSON = buf.String()
	} else {
		rawJSON = string(b)
	}
	return summary, result, true, rawJSON
}

func readOCROutputLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	limited := io.LimitReader(f, maxOCROutputBytes+1)
	b, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if len(b) > maxOCROutputBytes {
		return nil, fmt.Errorf("ocr output file too large")
	}
	return b, nil
}