package web

import (
	"bytes"
	"encoding/json"
	"html"
	"html/template"
	"strconv"
	"strings"

	"github.com/jo3qma/ocr-mng/internal/ocr"
)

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

func formatLineLabel(start, end int) string {
	if start <= 0 {
		return ""
	}
	if end <= 0 || end == start {
		return strconv.Itoa(start) + "行目"
	}
	return strconv.Itoa(start) + "–" + strconv.Itoa(end) + "行目"
}

func buildOCRResultView(result *ocr.Result) ocrResultView {
	if result == nil {
		return ocrResultView{}
	}
	byFile := map[string][]findingView{}
	var order []string
	for _, c := range result.Comments {
		path := strings.TrimSpace(c.FilePath)
		if path == "" {
			path = "—"
		}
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
			LineLabel:   formatLineLabel(c.StartLine, end),
			ContentHTML: template.HTML(html.EscapeString(strings.TrimSpace(c.Content))),
		})
	}
	out := make([]fileFindingsView, 0, len(order))
	for _, path := range order {
		out = append(out, fileFindingsView{FilePath: path, Items: byFile[path]})
	}
	return ocrResultView{HasParsedOutput: true, FindingsByFile: out}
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
	if pretty, err := json.MarshalIndent(&result, "", "  "); err == nil {
		rawJSON = string(pretty)
	} else {
		var buf bytes.Buffer
		if json.Indent(&buf, b, "", "  ") == nil {
			rawJSON = buf.String()
		} else {
			rawJSON = string(b)
		}
	}
	return summary, result, true, rawJSON
}