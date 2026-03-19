// Package planner provides test planning, strategy, and coverage analysis.
package planner

import (
	"fmt"
	"math"
)

// CoverageMetric represents a type of coverage metric
type CoverageMetric string

const (
	CoverageLine      CoverageMetric = "line"
	CoverageBranch    CoverageMetric = "branch"
	CoverageFunction  CoverageMetric = "function"
	CoverageStatement CoverageMetric = "statement"
	CoveragePath      CoverageMetric = "path"
)

// CoverageItem represents a single coverage item
type CoverageItem struct {
	Name       string         `json:"name"`
	Metric     CoverageMetric `json:"metric"`
	Total      int            `json:"total"`
	Covered    int            `json:"covered"`
	Percentage float64        `json:"percentage"`
}

// CoverageReport represents a complete coverage report
type CoverageReport struct {
	Module    string         `json:"module"`
	Items     []CoverageItem `json:"items"`
	Overall   float64        `json:"overall"`
	Timestamp int64          `json:"timestamp"`
}

// CoverageAnalyzer analyzes code coverage
type CoverageAnalyzer struct {
	metrics map[CoverageMetric]float64
}

// NewCoverageAnalyzer creates a new CoverageAnalyzer
func NewCoverageAnalyzer() *CoverageAnalyzer {
	return &CoverageAnalyzer{
		metrics: make(map[CoverageMetric]float64),
	}
}

// AnalyzeCoverage calculates coverage for given items
func (ca *CoverageAnalyzer) AnalyzeCoverage(items []CoverageItem) *CoverageReport {
	var totalCovered, totalItems int
	var report CoverageReport

	for _, item := range items {
		item.Percentage = ca.calculatePercentage(item.Covered, item.Total)
		report.Items = append(report.Items, item)

		totalCovered += item.Covered
		totalItems += item.Total

		ca.metrics[item.Metric] = item.Percentage
	}

	if totalItems > 0 {
		report.Overall = float64(totalCovered) / float64(totalItems) * 100
	}

	return &report
}

// AddCoverageItem adds a coverage item to the analyzer
func (ca *CoverageAnalyzer) AddCoverageItem(name string, metric CoverageMetric, total, covered int) CoverageItem {
	return CoverageItem{
		Name:       name,
		Metric:     metric,
		Total:      total,
		Covered:    covered,
		Percentage: ca.calculatePercentage(covered, total),
	}
}

// calculatePercentage calculates coverage percentage
func (ca *CoverageAnalyzer) calculatePercentage(covered, total int) float64 {
	if total == 0 {
		return 0.0
	}
	return math.Round(float64(covered)/float64(total)*10000) / 100
}

// GetMetric returns the coverage percentage for a specific metric
func (ca *CoverageAnalyzer) GetMetric(metric CoverageMetric) float64 {
	return ca.metrics[metric]
}

// CoverageGap represents a gap in coverage
type CoverageGap struct {
	FeatureID   string         `json:"feature_id"`
	FeatureName string         `json:"feature_name"`
	Metric      CoverageMetric `json:"metric"`
	Current     float64        `json:"current"`
	Target      float64        `json:"target"`
	Gap         float64        `json:"gap"`
}

// IdentifyGaps identifies coverage gaps compared to targets
func (ca *CoverageAnalyzer) IdentifyGaps(report *CoverageReport, target float64) []CoverageGap {
	var gaps []CoverageGap

	for _, item := range report.Items {
		if item.Percentage < target {
			gaps = append(gaps, CoverageGap{
				FeatureID:   item.Name,
				FeatureName: item.Name,
				Metric:      item.Metric,
				Current:     item.Percentage,
				Target:      target,
				Gap:         target - item.Percentage,
			})
		}
	}

	return gaps
}

// CoverageSummary provides a summary of coverage status
type CoverageSummary struct {
	Module          string   `json:"module"`
	Overall         float64  `json:"overall"`
	Status          string   `json:"status"`
	GapCount        int      `json:"gap_count"`
	Recommendations []string `json:"recommendations"`
}

// GenerateSummary generates a coverage summary
func (ca *CoverageAnalyzer) GenerateSummary(report *CoverageReport, target float64) *CoverageSummary {
	summary := &CoverageSummary{
		Module:          report.Module,
		Overall:         report.Overall,
		GapCount:        0,
		Recommendations: []string{},
	}

	if report.Overall >= target {
		summary.Status = "passed"
	} else if report.Overall >= target*0.8 {
		summary.Status = "warning"
		summary.Recommendations = append(summary.Recommendations,
			"Coverage is approaching target, focus on critical gaps")
	} else {
		summary.Status = "failed"
		summary.Recommendations = append(summary.Recommendations,
			"Coverage is below target, prioritize adding more test cases",
			"Review uncovered branches and paths",
			"Consider adding integration tests for complex flows")
	}

	gaps := ca.IdentifyGaps(report, target)
	summary.GapCount = len(gaps)

	return summary
}

// String returns string representation of CoverageReport
func (r *CoverageReport) String() string {
	return fmt.Sprintf("CoverageReport{Module: %s, Overall: %.2f%%}", r.Module, r.Overall)
}

// String returns string representation of CoverageSummary
func (s *CoverageSummary) String() string {
	return fmt.Sprintf("CoverageSummary{Module: %s, Status: %s, Overall: %.2f%%}",
		s.Module, s.Status, s.Overall)
}
