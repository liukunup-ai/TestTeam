// Package master provides the Master Agent for task decomposition, scheduling, and aggregation.
package master

import (
	"github.com/google/uuid"
	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

// Decomposer handles task decomposition - splitting complex tasks into subtasks.
type Decomposer struct {
	// MaxSubtasks defines the maximum number of subtasks a task can be split into
	MaxSubtasks int
}

// NewDecomposer creates a new Decomposer with default settings.
func NewDecomposer() *Decomposer {
	return &Decomposer{
		MaxSubtasks: 10,
	}
}

// DecomposeTask splits a complex task into smaller subtasks.
// It analyzes the task description and creates independent subtasks that can be executed in parallel.
func (d *Decomposer) DecomposeTask(task msgprotocol.TaskPayload) []msgprotocol.TaskPayload {
	// For simple tasks or tasks without decomposition hints, return as single task
	if len(task.Data) == 0 || !d.shouldDecompose(task) {
		return []msgprotocol.TaskPayload{task}
	}

	// Get decomposition hints from task data
	subtasksData, ok := task.Data["subtasks"].([]interface{})
	if !ok || len(subtasksData) == 0 {
		return []msgprotocol.TaskPayload{task}
	}

	// Limit the number of subtasks
	if len(subtasksData) > d.MaxSubtasks {
		subtasksData = subtasksData[:d.MaxSubtasks]
	}

	subtasks := make([]msgprotocol.TaskPayload, 0, len(subtasksData))
	for i, st := range subtasksData {
		stMap, ok := st.(map[string]interface{})
		if !ok {
			continue
		}

		subtask := msgprotocol.TaskPayload{
			TaskID:      uuid.New().String(),
			Title:       getStringValue(stMap, "title", task.Title+" - Subtask "+string(rune('A'+i))),
			Description: getStringValue(stMap, "description", task.Description),
			Data:        getMapValue(stMap),
			Priority:    task.Priority,
			Deadline:    task.Deadline,
			DependsOn:   []string{},
		}

		// Set dependency on parent task
		subtask.DependsOn = append(subtask.DependsOn, task.TaskID)
		subtasks = append(subtasks, subtask)
	}

	// If no valid subtasks were created, return original task
	if len(subtasks) == 0 {
		return []msgprotocol.TaskPayload{task}
	}

	return subtasks
}

// shouldDecompose determines if a task should be decomposed based on its complexity.
func (d *Decomposer) shouldDecompose(task msgprotocol.TaskPayload) bool {
	// Check for explicit decomposition flag
	if decompose, ok := task.Data["decompose"].(bool); ok && decompose {
		return true
	}

	// Check for explicit subtasks array
	if _, ok := task.Data["subtasks"]; ok {
		return true
	}

	// For now, don't auto-decompose based on description length
	// This can be enhanced with LLM-based analysis
	return false
}

// getStringValue safely retrieves a string value from a map.
func getStringValue(m map[string]interface{}, key, defaultValue string) string {
	if v, ok := m[key].(string); ok && v != "" {
		return v
	}
	return defaultValue
}

// getMapValue safely retrieves a map value from a map.
func getMapValue(m map[string]interface{}) map[string]interface{} {
	if v, ok := m["data"].(map[string]interface{}); ok {
		return v
	}
	return nil
}
