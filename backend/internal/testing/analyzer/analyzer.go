package analyzer

import (
	"regexp"
	"strings"
)

var (
	timeConstraintRegex       = regexp.MustCompile(`(?i)(\d+(?:\.\d+)?)\s*(ms|second|sec|minute|min|hour|h)`)
	resourceConstraintRegex   = regexp.MustCompile(`(?i)(max|limit|at most)\s+(\d+)\s*(request|user|connection|thread|process)`)
	permissionConstraintRegex = regexp.MustCompile(`(?i)(require|need|must have)\s+(admin|root|admin|permission|privilege|role)`)

	securityRiskRegex    = regexp.MustCompile(`(?i)(security|vulnerability|attack|injection|breach|exploit)`)
	performanceRiskRegex = regexp.MustCompile(`(?i)(slow|timeout|bottleneck|memory leak|deadlock|scale)`)
	dataRiskRegex        = regexp.MustCompile(`(?i)(data loss|corruption|consistency|race condition|transaction)`)
)

type Analyzer struct{}

func New() *Analyzer {
	return &Analyzer{}
}

func (a *Analyzer) Analyze(requirementText string) *AnalysisResult {
	result := &AnalysisResult{
		Requirements: make([]Requirement, 0),
	}

	if strings.TrimSpace(requirementText) == "" {
		result.Error = "empty requirement text"
		return result
	}

	req := Requirement{
		OriginalText: requirementText,
		Summary:      a.generateSummary(requirementText),
		Targets:      a.extractTargets(requirementText),
		TestTypes:    DetectTestTypes(requirementText),
		Constraints:  a.extractConstraints(requirementText),
		Risks:        a.extractRisks(requirementText),
	}

	if len(req.TestTypes) > 0 {
		result.PrimaryType = req.TestTypes[0]
	}

	result.Requirements = append(result.Requirements, req)
	result.Summary = a.generateAnalysisSummary(req)

	return result
}

func (a *Analyzer) generateSummary(text string) string {
	text = strings.TrimSpace(text)
	if len(text) <= 100 {
		return text
	}
	return text[:97] + "..."
}

func (a *Analyzer) extractTargets(text string) []TestTarget {
	targets := make([]TestTarget, 0)
	textLower := strings.ToLower(text)

	targetPatterns := []struct {
		keywords   []string
		targetType string
	}{
		{[]string{"api", "endpoint", "rest", "http"}, "endpoint"},
		{[]string{"function", "method", "procedure"}, "function"},
		{[]string{"database", "db", "table", "query", "sql"}, "database"},
		{[]string{"service", "microservice"}, "service"},
		{[]string{"module", "component"}, "module"},
		{[]string{"user", "login", "auth"}, "authentication"},
		{[]string{"payment", "transaction"}, "transaction"},
	}

	seenTypes := make(map[string]bool)
	for _, pattern := range targetPatterns {
		for _, kw := range pattern.keywords {
			if strings.Contains(textLower, kw) && !seenTypes[pattern.targetType] {
				targets = append(targets, TestTarget{
					Name:        pattern.targetType,
					Type:        pattern.targetType,
					Description: a.describeTarget(pattern.targetType),
				})
				seenTypes[pattern.targetType] = true
				break
			}
		}
	}

	if len(targets) == 0 {
		targets = append(targets, TestTarget{
			Name:        "general",
			Type:        "general",
			Description: "General functionality",
		})
	}

	return targets
}

func (a *Analyzer) describeTarget(targetType string) string {
	descriptions := map[string]string{
		"endpoint":       "API endpoint functionality",
		"function":       "Function or method behavior",
		"database":       "Database operations and queries",
		"service":        "Microservice operations",
		"module":         "Module or component behavior",
		"authentication": "User authentication and authorization",
		"transaction":    "Payment or transaction processing",
		"general":        "General functionality",
	}
	if desc, ok := descriptions[targetType]; ok {
		return desc
	}
	return targetType
}

func (a *Analyzer) extractConstraints(text string) []Constraint {
	constraints := make([]Constraint, 0)

	if matches := timeConstraintRegex.FindStringSubmatch(text); len(matches) > 0 {
		constraints = append(constraints, Constraint{
			Type:        "time",
			Value:       matches[0],
			Description: "Time-based constraint identified",
		})
	}

	if matches := resourceConstraintRegex.FindStringSubmatch(text); len(matches) > 0 {
		constraints = append(constraints, Constraint{
			Type:        "resource",
			Value:       matches[0],
			Description: "Resource limit constraint identified",
		})
	}

	if matches := permissionConstraintRegex.FindStringSubmatch(text); len(matches) > 0 {
		constraints = append(constraints, Constraint{
			Type:        "permission",
			Value:       matches[0],
			Description: "Permission requirement identified",
		})
	}

	textLower := strings.ToLower(text)
	if strings.Contains(textLower, "concurrent") || strings.Contains(textLower, "parallel") {
		constraints = append(constraints, Constraint{
			Type:        "concurrency",
			Value:       "concurrent",
			Description: "Concurrent execution required",
		})
	}

	return constraints
}

func (a *Analyzer) extractRisks(text string) []Risk {
	risks := make([]Risk, 0)

	if securityRiskRegex.MatchString(text) {
		risks = append(risks, Risk{
			Description: "Security considerations identified in requirements",
			Severity:    "high",
			Category:    "security",
		})
	}

	if performanceRiskRegex.MatchString(text) {
		risks = append(risks, Risk{
			Description: "Performance concerns identified",
			Severity:    "medium",
			Category:    "performance",
		})
	}

	if dataRiskRegex.MatchString(text) {
		risks = append(risks, Risk{
			Description: "Data integrity concerns identified",
			Severity:    "high",
			Category:    "data",
		})
	}

	textLower := strings.ToLower(text)
	if strings.Contains(textLower, "fail") || strings.Contains(textLower, "error") {
		risks = append(risks, Risk{
			Description: "Error handling requirements present",
			Severity:    "medium",
			Category:    "reliability",
		})
	}

	return risks
}

func (a *Analyzer) generateAnalysisSummary(req Requirement) string {
	parts := []string{}

	if len(req.TestTypes) > 0 {
		types := make([]string, len(req.TestTypes))
		for i, t := range req.TestTypes {
			types[i] = string(t)
		}
		parts = append(parts, "Test types: "+strings.Join(types, ", "))
	}

	if len(req.Targets) > 0 {
		parts = append(parts, "Targets: "+strings.Join(func() []string {
			names := make([]string, len(req.Targets))
			for i, t := range req.Targets {
				names[i] = t.Name
			}
			return names
		}(), ", "))
	}

	if len(req.Constraints) > 0 {
		parts = append(parts, "Constraints: "+string(rune(len(req.Constraints)))+" identified")
	}

	if len(req.Risks) > 0 {
		parts = append(parts, "Risks: "+string(rune(len(req.Risks)))+" identified")
	}

	return strings.Join(parts, " | ")
}
