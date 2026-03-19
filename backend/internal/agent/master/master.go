package master

import (
	"fmt"

	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

// Master is the Master Agent that coordinates task decomposition, scheduling, and aggregation.
type Master struct {
	Decomposer *Decomposer
	Scheduler  *Scheduler
	Aggregator *Aggregator
}

// NewMaster creates a new Master Agent with default components.
func NewMaster() *Master {
	return &Master{
		Decomposer: NewDecomposer(),
		Scheduler:  NewScheduler(),
		Aggregator: NewAggregator(),
	}
}

// TaskAssignment holds a task and its assigned worker.
type TaskAssignment struct {
	Task   msgprotocol.TaskPayload
	Worker msgprotocol.AgentInfo
}

// ProcessTask processes a task through the full Master Agent workflow:
// 1. Decompose the task into subtasks
// 2. Schedule each subtask to a worker
// 3. Aggregate results from all subtasks
//
// Note: This is a synchronous implementation. In a real system, the execution
// would be asynchronous and would require callbacks or a message queue.
func (m *Master) ProcessTask(task msgprotocol.TaskPayload) *AggregatedResult {
	// Step 1: Decompose the task
	subtasks := m.Decomposer.DecomposeTask(task)

	// If there's only one subtask and it's the same as the original, execute directly
	if len(subtasks) == 1 && subtasks[0].TaskID == task.TaskID {
		// In a real system, this would execute the task
		// For now, return a placeholder result
		return &AggregatedResult{
			TaskID:        task.TaskID,
			Success:       true,
			Results:       []msgprotocol.ResultPayload{},
			Output:        "Task executed directly (no decomposition needed)",
			TotalDuration: 0,
		}
	}

	// Step 2: Return subtasks for scheduling
	// In a real implementation, this would send tasks to workers
	// and collect results asynchronously
	//
	// For demonstration, we return the decomposition results
	return &AggregatedResult{
		TaskID:  task.TaskID,
		Success: true,
		Output:  fmt.Sprintf("Task decomposed into %d subtasks", len(subtasks)),
		Results: []msgprotocol.ResultPayload{},
	}
}

// ProcessSubtasks schedules subtasks to available workers.
// Returns a list of task assignments.
func (m *Master) ProcessSubtasks(subtasks []msgprotocol.TaskPayload, workers []AgentMeta) []TaskAssignment {
	assignments := make([]TaskAssignment, 0, len(subtasks))

	for _, subtask := range subtasks {
		worker := m.Scheduler.ScheduleTask(subtask, workers)
		if worker != nil {
			assignments = append(assignments, TaskAssignment{
				Task:   subtask,
				Worker: *worker,
			})
		}
	}

	return assignments
}

// AggregateTaskResults aggregates results from subtask executions.
func (m *Master) AggregateTaskResults(taskID string, results []msgprotocol.ResultPayload) *AggregatedResult {
	return m.Aggregator.AggregateResults(taskID, results)
}
