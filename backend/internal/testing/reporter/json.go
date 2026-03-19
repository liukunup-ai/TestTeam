package reporter

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/test-agent/backend/internal/testing/executor"
)

type JSONReporter struct{}

func NewJSONReporter() *JSONReporter {
	return &JSONReporter{}
}

type Report struct {
	Title     string                 `json:"title"`
	Project   string                 `json:"project"`
	Generated time.Time              `json:"generated"`
	Summary   *TestSummary           `json:"summary"`
	Results   []*executor.TestResult `json:"results"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

func (r *JSONReporter) Generate(results []*executor.TestResult, config *ReportConfig) (string, error) {
	if config == nil {
		config = DefaultReportConfig()
	}

	summary := SummarizeResults(results)

	report := &Report{
		Title:     config.Title,
		Project:   config.ProjectName,
		Generated: config.GeneratedAt,
		Summary:   summary,
		Results:   results,
		Metadata:  config.toMap(),
	}

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal report: %w", err)
	}

	return string(data), nil
}

func (r *JSONReporter) GenerateSummary(results []*executor.TestResult, config *ReportConfig) (string, error) {
	if config == nil {
		config = DefaultReportConfig()
	}

	summary := SummarizeResults(results)

	summaryReport := struct {
		Title     string       `json:"title"`
		Project   string       `json:"project"`
		Generated time.Time    `json:"generated"`
		Summary   *TestSummary `json:"summary"`
	}{
		Title:     config.Title,
		Project:   config.ProjectName,
		Generated: config.GeneratedAt,
		Summary:   summary,
	}

	data, err := json.MarshalIndent(summaryReport, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal summary: %w", err)
	}

	return string(data), nil
}

func (c *ReportConfig) toMap() map[string]interface{} {
	if c == nil {
		return nil
	}
	return map[string]interface{}{
		"include_screenshots": c.IncludeScreenshots,
		"include_logs":        c.IncludeLogs,
	}
}
