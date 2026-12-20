package runfailure

import (
	"fmt"
	"strings"
)

// BuildTechnicalDetails renders operator-facing detail text for the disclosure block.
func BuildTechnicalDetails(errorMessage string, cls Classification) string {
	var b strings.Builder
	if msg := strings.TrimSpace(errorMessage); msg != "" {
		b.WriteString(msg)
	}
	appendSection := func(heading, body string) {
		body = strings.TrimSpace(body)
		if body == "" {
			return
		}
		if b.Len() > 0 {
			b.WriteString("\n\n")
		}
		if heading != "" {
			b.WriteString(heading)
			b.WriteString("\n")
		}
		b.WriteString(body)
	}
	if len(cls.Evidence.WarningLines) > 0 {
		appendSection("Warnings:", strings.Join(cls.Evidence.WarningLines, "\n"))
	}
	if cls.Evidence.Elapsed != "" {
		appendSection("", fmt.Sprintf("elapsed: %s", cls.Evidence.Elapsed))
	}
	if cls.Evidence.TotalItems > 0 && cls.Evidence.FailedItems > 0 {
		appendSection("", fmt.Sprintf("coverage: %d/%d items failed", cls.Evidence.FailedItems, cls.Evidence.TotalItems))
	}
	if cls.Evidence.HTTPStatus > 0 {
		appendSection("", fmt.Sprintf("HTTP %d", cls.Evidence.HTTPStatus))
	}
	if cls.Category == CategoryProviderUnavailable && cls.Evidence.Provider != "" {
		line := cls.Evidence.Provider
		if cls.Evidence.Model != "" {
			line += " / " + cls.Evidence.Model
		}
		appendSection("", "provider: "+line)
	}
	return b.String()
}