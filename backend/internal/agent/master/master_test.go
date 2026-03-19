package master

import (
	"testing"

	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

func TestDecomposeTask_NoDecomposition(t *testing.T) {
	d := NewDecomposer()

	task := msgprotocol.TaskPayload{
		TaskID:      "task-1",
		Title:       "Simple Task",
		Description: "A simple task that doesn't need decomposition",
		Priority:    msgprotocol.PriorityNormal,
	}

	subtasks := d.DecomposeTask(task)

	if len(subtasks) != 1 {
		t.Errorf("Expected 1 subtask, got %d", len(subtasks))
	}

	if subtasks[0].TaskID != task.TaskID {
		t.Errorf("Expected task ID %s, got %s", task.TaskID, subtasks[0].TaskID)
	}
}

func TestDecomposeTask_WithSubtasks(t *testing.T) {
	d := NewDecomposer()

	task := msgprotocol.TaskPayload{
		TaskID:      "task-1",
		Title:       "Complex Task",
		Description: "A complex task that needs decomposition",
		Data: map[string]interface{}{
			"decompose": true,
			"subtasks": []interface{}{
				map[string]interface{}{
					"title":       "Subtask A",
					"description": "First subtask",
				},
				map[string]interface{}{
					"title":       "Subtask B",
					"description": "Second subtask",
				},
			},
		},
		Priority: msgprotocol.PriorityHigh,
	}

	subtasks := d.DecomposeTask(task)

	if len(subtasks) != 2 {
		t.Errorf("Expected 2 subtasks, got %d", len(subtasks))
	}

	// Verify subtask titles
	if subtasks[0].Title != "Subtask A" {
		t.Errorf("Expected first subtask title 'Subtask A', got '%s'", subtasks[0].Title)
	}
	if subtasks[1].Title != "Subtask B" {
		t.Errorf("Expected second subtask title 'Subtask B', got '%s'", subtasks[1].Title)
	}

	// Verify dependencies
	if len(subtasks[0].DependsOn) == 0 || subtasks[0].DependsOn[0] != task.TaskID {
		t.Errorf("Expected dependency on parent task")
	}
}

func TestDecomposeTask_MaxSubtasks(t *testing.T) {
	d := NewDecomposer()
	d.MaxSubtasks = 3

	subtasksData := make([]interface{}, 0)
	for i := 0; i < 5; i++ {
		subtasksData = append(subtasksData, map[string]interface{}{
			"title": "Subtask",
		})
	}

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
		Data: map[string]interface{}{
			"subtasks": subtasksData,
		},
	}

	subtasks := d.DecomposeTask(task)

	if len(subtasks) != 3 {
		t.Errorf("Expected 3 subtasks (max), got %d", len(subtasks))
	}
}

func TestScheduler_ScheduleTask_NoWorkers(t *testing.T) {
	s := NewScheduler()

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
	}

	worker := s.ScheduleTask(task, nil)
	if worker != nil {
		t.Error("Expected nil worker when no workers provided")
	}

	worker = s.ScheduleTask(task, []AgentMeta{})
	if worker != nil {
		t.Error("Expected nil worker when empty workers list provided")
	}
}

func TestScheduler_ScheduleTask_AllOffline(t *testing.T) {
	s := NewScheduler()

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
	}

	workers := []AgentMeta{
		{Info: msgprotocol.AgentInfo{ID: "w1", Status: msgprotocol.AgentStatusOffline}},
		{Info: msgprotocol.AgentInfo{ID: "w2", Status: msgprotocol.AgentStatusOffline}},
	}

	worker := s.ScheduleTask(task, workers)
	if worker != nil {
		t.Error("Expected nil worker when all workers are offline")
	}
}

func TestScheduler_ScheduleTask_PreferIdle(t *testing.T) {
	s := NewScheduler()

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
	}

	workers := []AgentMeta{
		{Info: msgprotocol.AgentInfo{ID: "busy-worker", Status: msgprotocol.AgentStatusBusy}, Load: 50},
		{Info: msgprotocol.AgentInfo{ID: "idle-worker", Status: msgprotocol.AgentStatusIdle}, Load: 30},
	}

	worker := s.ScheduleTask(task, workers)
	if worker == nil {
		t.Fatal("Expected a worker to be selected")
	}

	// Idle worker should be preferred
	if worker.ID != "idle-worker" {
		t.Errorf("Expected idle-worker to be selected, got %s", worker.ID)
	}
}

func TestScheduler_ScheduleTask_PreferLowerLoad(t *testing.T) {
	s := NewScheduler()

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
	}

	workers := []AgentMeta{
		{Info: msgprotocol.AgentInfo{ID: "high-load", Status: msgprotocol.AgentStatusBusy}, Load: 80},
		{Info: msgprotocol.AgentInfo{ID: "low-load", Status: msgprotocol.AgentStatusBusy}, Load: 20},
	}

	worker := s.ScheduleTask(task, workers)
	if worker == nil {
		t.Fatal("Expected a worker to be selected")
	}

	// Lower load worker should be preferred
	if worker.ID != "low-load" {
		t.Errorf("Expected low-load to be selected, got %s", worker.ID)
	}
}

func TestScheduler_ScheduleTask_Capabilities(t *testing.T) {
	s := NewScheduler()

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
		Data: map[string]interface{}{
			"required_capabilities": []interface{}{"browser", "api"},
		},
	}

	workers := []AgentMeta{
		{Info: msgprotocol.AgentInfo{ID: "no-caps"}, Capabilites: []string{}},
		{Info: msgprotocol.AgentInfo{ID: "with-caps"}, Capabilites: []string{"browser", "api"}},
	}

	worker := s.ScheduleTask(task, workers)
	if worker == nil {
		t.Fatal("Expected a worker to be selected")
	}

	// Worker with matching capabilities should be preferred
	if worker.ID != "with-caps" {
		t.Errorf("Expected worker with capabilities to be selected, got %s", worker.ID)
	}
}

func TestAggregator_AggregateResults_NoResults(t *testing.T) {
	a := NewAggregator()

	result := a.AggregateResults("task-1", nil)
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}

	if result.Success {
		t.Error("Expected failure when no results provided")
	}
}

func TestAggregator_AggregateResults_AllSuccess(t *testing.T) {
	a := NewAggregator()

	results := []msgprotocol.ResultPayload{
		{TaskID: "sub-1", Success: true, Output: "Result 1", Duration: 100},
		{TaskID: "sub-2", Success: true, Output: "Result 2", Duration: 200},
	}

	result := a.AggregateResults("task-1", results)
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}

	if !result.Success {
		t.Error("Expected success when all results are successful")
	}

	if result.TotalDuration != 300 {
		t.Errorf("Expected total duration 300, got %d", result.TotalDuration)
	}
}

func TestAggregator_AggregateResults_WithFailure(t *testing.T) {
	a := NewAggregator()

	results := []msgprotocol.ResultPayload{
		{TaskID: "sub-1", Success: true, Duration: 100},
		{TaskID: "sub-2", Success: false, Duration: 50},
	}

	result := a.AggregateResults("task-1", results)
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}

	if result.Success {
		t.Error("Expected failure when any result fails")
	}
}

func TestAggregator_AggregateResults_ConflictDetection(t *testing.T) {
	a := NewAggregator()

	results := []msgprotocol.ResultPayload{
		{
			TaskID:   "sub-1",
			Success:  true,
			Result:   map[string]interface{}{"count": 100.0},
			Duration: 100,
		},
		{
			TaskID:   "sub-2",
			Success:  true,
			Result:   map[string]interface{}{"count": 10.0}, // 90% different
			Duration: 100,
		},
	}

	result := a.AggregateResults("task-1", results)
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}

	// Should detect conflict due to 90% difference
	if len(result.Conflicts) == 0 {
		t.Error("Expected conflict to be detected")
	}
}

func TestMaster_ProcessTask_NoDecomposition(t *testing.T) {
	m := NewMaster()

	task := msgprotocol.TaskPayload{
		TaskID:      "task-1",
		Title:       "Simple Task",
		Description: "A simple task",
		Priority:    msgprotocol.PriorityNormal,
	}

	result := m.ProcessTask(task)
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}

	if !result.Success {
		t.Error("Expected success for simple task")
	}
}

func TestMaster_ProcessTask_WithDecomposition(t *testing.T) {
	m := NewMaster()

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
		Data: map[string]interface{}{
			"decompose": true,
			"subtasks": []interface{}{
				map[string]interface{}{"title": "Subtask 1"},
				map[string]interface{}{"title": "Subtask 2"},
			},
		},
	}

	result := m.ProcessTask(task)
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}

	// Should indicate decomposition happened
	if result.Output == "" {
		t.Error("Expected output to describe decomposition")
	}
}

func TestMaster_ProcessSubtasks(t *testing.T) {
	m := NewMaster()

	subtasks := []msgprotocol.TaskPayload{
		{TaskID: "sub-1", Title: "Subtask 1"},
		{TaskID: "sub-2", Title: "Subtask 2"},
	}

	workers := []AgentMeta{
		{Info: msgprotocol.AgentInfo{ID: "worker-1", Status: msgprotocol.AgentStatusIdle}, Load: 10},
	}

	assignments := m.ProcessSubtasks(subtasks, workers)

	if len(assignments) == 0 {
		t.Error("Expected at least one assignment")
	}
}

func TestMaster_AggregateTaskResults(t *testing.T) {
	m := NewMaster()

	results := []msgprotocol.ResultPayload{
		{TaskID: "sub-1", Success: true, Duration: 100},
		{TaskID: "sub-2", Success: true, Duration: 200},
	}

	aggregated := m.AggregateTaskResults("task-1", results)

	if aggregated == nil {
		t.Fatal("Expected aggregated result to not be nil")
	}

	if !aggregated.Success {
		t.Error("Expected success when all results succeed")
	}

	if aggregated.TotalDuration != 300 {
		t.Errorf("Expected total duration 300, got %d", aggregated.TotalDuration)
	}
}
