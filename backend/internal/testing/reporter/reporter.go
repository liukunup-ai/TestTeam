package reporter

import (
	"fmt"
	"time"

	"github.com/test-agent/backend/internal/testing/executor"
)

type TestSummary struct {
	TotalTests int                    `json:"total_tests"`
	Passed     int                    `json:"passed"`
	Failed     int                    `json:"failed"`
	Skipped    int                    `json:"skipped"`
	TotalTime  int64                  `json:"total_time"`
	PassRate   float64                `json:"pass_rate"`
	Failures   []TestFailure          `json:"failures,omitempty"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

type TestFailure struct {
	TestID   string `json:"test_id"`
	Name     string `json:"name"`
	Error    string `json:"error"`
	Duration int64  `json:"duration"`
}

type ReportConfig struct {
	Title              string
	ProjectName        string
	GeneratedAt        time.Time
	IncludeScreenshots bool
	IncludeLogs        bool
}

func DefaultReportConfig() *ReportConfig {
	return &ReportConfig{
		Title:              "Test Report",
		ProjectName:        "OpenPanda",
		GeneratedAt:        time.Now(),
		IncludeScreenshots: true,
		IncludeLogs:        false,
	}
}

type ReportGenerator interface {
	Generate(results []*executor.TestResult, config *ReportConfig) (string, error)
}

func SummarizeResults(results []*executor.TestResult) *TestSummary {
	summary := &TestSummary{
		TotalTests: len(results),
		Metadata:   make(map[string]interface{}),
	}

	var totalTime int64

	for _, result := range results {
		totalTime += result.Duration

		switch result.Status {
		case "passed":
			summary.Passed++
		case "failed":
			summary.Failed++
			summary.Failures = append(summary.Failures, TestFailure{
				TestID:   result.ID,
				Name:     result.Name,
				Error:    result.Error,
				Duration: result.Duration,
			})
		case "skipped":
			summary.Skipped++
		default:
			summary.Skipped++
		}
	}

	summary.TotalTime = totalTime

	if summary.TotalTests > 0 {
		summary.PassRate = float64(summary.Passed) / float64(summary.TotalTests) * 100
	}

	return summary
}

func FormatDuration(ms int64) string {
	if ms < 1000 {
		return fmt.Sprintf("%dms", ms)
	}
	seconds := ms / 1000
	if seconds < 60 {
		return fmt.Sprintf("%.1fs", float64(seconds))
	}
	minutes := seconds / 60
	remainingSeconds := seconds % 60
	return fmt.Sprintf("%dm %ds", minutes, remainingSeconds)
}
