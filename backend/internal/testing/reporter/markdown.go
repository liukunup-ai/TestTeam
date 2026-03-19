package reporter

import (
	"fmt"
	"strings"

	"github.com/test-agent/backend/internal/testing/executor"
)

type MarkdownReporter struct{}

func NewMarkdownReporter() *MarkdownReporter {
	return &MarkdownReporter{}
}

func (r *MarkdownReporter) Generate(results []*executor.TestResult, config *ReportConfig) (string, error) {
	if config == nil {
		config = DefaultReportConfig()
	}

	summary := SummarizeResults(results)

	var b strings.Builder
	b.WriteString(fmt.Sprintf("# %s\n\n", config.Title))
	b.WriteString(fmt.Sprintf("**Project:** %s\n\n", config.ProjectName))
	b.WriteString(fmt.Sprintf("**Generated:** %s\n\n", config.GeneratedAt.Format("2006-01-02 15:04:05")))

	b.WriteString("## Summary\n\n")
	b.WriteString(fmt.Sprintf("- **Total:** %d\n", summary.TotalTests))
	b.WriteString(fmt.Sprintf("- **Passed:** %d\n", summary.Passed))
	b.WriteString(fmt.Sprintf("- **Failed:** %d\n", summary.Failed))
	b.WriteString(fmt.Sprintf("- **Skipped:** %d\n", summary.Skipped))
	b.WriteString(fmt.Sprintf("- **Pass Rate:** %.1f%%\n\n", summary.PassRate))

	if len(results) > 0 {
		b.WriteString("## Test Results\n\n")
		for _, result := range results {
			status := "✅"
			if result.Status == "failed" {
				status = "❌"
			} else if result.Status == "skipped" {
				status = "⏭️"
			}
			b.WriteString(fmt.Sprintf("%s **%s**: %s\n", status, result.Name, result.Status))
			if result.Error != "" {
				b.WriteString(fmt.Sprintf("   - Error: %s\n", result.Error))
			}
		}
	}

	return b.String(), nil
}
