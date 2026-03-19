package master

import (
	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

// Aggregator handles result aggregation from multiple subtasks.
type Aggregator struct {
	// ConflictThreshold defines the threshold for detecting conflicts
	ConflictThreshold float64
}

// AggregatedResult contains the aggregated result from multiple subtasks.
type AggregatedResult struct {
	TaskID        string                      `json:"task_id"`
	Success       bool                        `json:"success"`
	Results       []msgprotocol.ResultPayload `json:"results"`
	Output        string                      `json:"output"`
	Conflicts     []Conflict                  `json:"conflicts,omitempty"`
	TotalDuration int64                       `json:"total_duration"`
}

// Conflict represents a conflict between two or more results.
type Conflict struct {
	Type     string                 `json:"type"`
	Message  string                 `json:"message"`
	Affected []string               `json:"affected"` // Task IDs involved
	Details  map[string]interface{} `json:"details,omitempty"`
}

// NewAggregator creates a new Aggregator with default settings.
func NewAggregator() *Aggregator {
	return &Aggregator{
		ConflictThreshold: 0.5, // 50% difference triggers conflict detection
	}
}

// AggregateResults aggregates results from multiple subtasks.
func (a *Aggregator) AggregateResults(taskID string, results []msgprotocol.ResultPayload) *AggregatedResult {
	if len(results) == 0 {
		return &AggregatedResult{
			TaskID:  taskID,
			Success: false,
			Output:  "No results to aggregate",
		}
	}

	// Check overall success
	allSuccess := true
	var totalDuration int64
	var outputs []string

	for _, r := range results {
		if !r.Success {
			allSuccess = false
		}
		totalDuration += r.Duration
		if r.Output != "" {
			outputs = append(outputs, r.Output)
		}
	}

	// Detect conflicts
	conflicts := a.detectConflicts(results)

	// Combine outputs
	output := combineOutputs(outputs)

	return &AggregatedResult{
		TaskID:        taskID,
		Success:       allSuccess,
		Results:       results,
		Output:        output,
		Conflicts:     conflicts,
		TotalDuration: totalDuration,
	}
}

// detectConflicts detects conflicts between results.
func (a *Aggregator) detectConflicts(results []msgprotocol.ResultPayload) []Conflict {
	if len(results) < 2 {
		return nil
	}

	conflicts := make([]Conflict, 0)

	// Check for result value conflicts
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			conflict := a.checkConflict(results[i], results[j])
			if conflict != nil {
				conflicts = append(conflicts, *conflict)
			}
		}
	}

	return conflicts
}

// checkConflict checks if two results have conflicting values.
func (a *Aggregator) checkConflict(r1, r2 msgprotocol.ResultPayload) *Conflict {
	// Skip if either result is not successful
	if !r1.Success || !r2.Success {
		return nil
	}

	// Compare result maps for conflicting values
	if r1.Result != nil && r2.Result != nil {
		for key, val1 := range r1.Result {
			if val2, ok := r2.Result[key]; ok {
				// Check for numeric conflicts
				if num1, ok1 := toFloat64(val1); ok1 {
					if num2, ok2 := toFloat64(val2); ok2 {
						diff := absFloat64(num1 - num2)
						avg := (absFloat64(num1) + absFloat64(num2)) / 2
						if avg > 0 && diff/avg > a.ConflictThreshold {
							return &Conflict{
								Type:     "value_conflict",
								Message:  "Conflicting values detected for key: " + key,
								Affected: []string{r1.TaskID, r2.TaskID},
								Details: map[string]interface{}{
									"key":    key,
									"value1": val1,
									"value2": val2,
								},
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// combineOutputs combines multiple output strings.
func combineOutputs(outputs []string) string {
	if len(outputs) == 0 {
		return ""
	}
	if len(outputs) == 1 {
		return outputs[0]
	}

	result := ""
	for i, o := range outputs {
		if i > 0 {
			result += "\n---\n"
		}
		result += o
	}
	return result
}

// toFloat64 converts a value to float64.
func toFloat64(v interface{}) (float64, bool) {
	switch val := v.(type) {
	case float64:
		return val, true
	case float32:
		return float64(val), true
	case int:
		return float64(val), true
	case int64:
		return float64(val), true
	default:
		return 0, false
	}
}

// absFloat64 returns the absolute value of a float64.
func absFloat64(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
