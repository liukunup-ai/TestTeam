package worker

import (
	"testing"

	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

func TestNewWorker(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser", "api"})

	if worker.ID != "w1" {
		t.Errorf("Expected ID 'w1', got '%s'", worker.ID)
	}
	if worker.Name != "Worker 1" {
		t.Errorf("Expected Name 'Worker 1', got '%s'", worker.Name)
	}
	if worker.Status != msgprotocol.AgentStatusIdle {
		t.Errorf("Expected status 'idle', got '%s'", worker.Status)
	}
	if len(worker.Capabilities) != 2 {
		t.Errorf("Expected 2 capabilities, got %d", len(worker.Capabilities))
	}
}

func TestWorker_GetAgentInfo(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	info := worker.GetAgentInfo()

	if info.ID != "w1" {
		t.Errorf("Expected ID 'w1', got '%s'", info.ID)
	}
	if info.Role != "worker" {
		t.Errorf("Expected role 'worker', got '%s'", info.Role)
	}
	if info.Status != msgprotocol.AgentStatusIdle {
		t.Errorf("Expected status 'idle', got '%s'", info.Status)
	}
}

func TestWorker_ExecuteTask(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	task := msgprotocol.TaskPayload{
		TaskID:      "task-1",
		Title:       "Test Task",
		Description: "A test task",
		Priority:    msgprotocol.PriorityNormal,
	}

	result := worker.ExecuteTask(task)

	if result == nil {
		t.Fatal("Expected result to not be nil")
	}
	if result.TaskID != "task-1" {
		t.Errorf("Expected task ID 'task-1', got '%s'", result.TaskID)
	}
	if !result.Success {
		t.Error("Expected success to be true")
	}
	if worker.Status != msgprotocol.AgentStatusIdle {
		t.Errorf("Expected worker status to be idle after task execution, got '%s'", worker.Status)
	}
}

func TestWorker_ExecuteTask_WithHandler(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	// Test error handler
	task := msgprotocol.TaskPayload{
		TaskID: "task-error",
		Data:   map[string]interface{}{"handler": "error"},
	}

	result := worker.ExecuteTask(task)

	if result.Success {
		t.Error("Expected success to be false for error handler")
	}

	// Test success handler
	task2 := msgprotocol.TaskPayload{
		TaskID: "task-success",
		Data:   map[string]interface{}{"handler": "success"},
	}

	result2 := worker.ExecuteTask(task2)

	if !result2.Success {
		t.Error("Expected success to be true for success handler")
	}
}

func TestWorker_Register(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	err := worker.Register()
	if err != nil {
		t.Errorf("Expected no error, got '%v'", err)
	}

	if worker.Status != msgprotocol.AgentStatusIdle {
		t.Errorf("Expected status 'idle' after registration, got '%s'", worker.Status)
	}
}

func TestWorker_Register_WithoutID(t *testing.T) {
	worker := NewWorker("", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	err := worker.Register()
	if err == nil {
		t.Error("Expected error when registering without ID")
	}
}

func TestWorker_Register_WithoutTenantID(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "", []string{"browser"})

	err := worker.Register()
	if err == nil {
		t.Error("Expected error when registering without tenant ID")
	}
}

func TestWorker_Heartbeat(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	err := worker.Heartbeat()
	if err != nil {
		t.Errorf("Expected no error, got '%v'", err)
	}
}

func TestWorker_Heartbeat_WhenOffline(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker.SetOffline()

	err := worker.Heartbeat()
	if err == nil {
		t.Error("Expected error when heartbeat while offline")
	}
}

func TestWorker_SetStatus(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	err := worker.SetStatus(msgprotocol.AgentStatusBusy)
	if err != nil {
		t.Errorf("Expected no error, got '%v'", err)
	}
	if worker.Status != msgprotocol.AgentStatusBusy {
		t.Errorf("Expected status 'busy', got '%s'", worker.Status)
	}
}

func TestWorker_SetStatus_FromOffline(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker.SetOffline()

	err := worker.SetStatus(msgprotocol.AgentStatusIdle)
	if err == nil {
		t.Error("Expected error when changing status from offline")
	}
}

func TestWorker_HasCapability(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser", "api"})

	if !worker.HasCapability("browser") {
		t.Error("Expected worker to have 'browser' capability")
	}
	if !worker.HasCapability("api") {
		t.Error("Expected worker to have 'api' capability")
	}
	if worker.HasCapability("data") {
		t.Error("Expected worker to not have 'data' capability")
	}
}

func TestWorker_GetLoad(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	// Idle worker should have 0 load
	if worker.GetLoad() != 0 {
		t.Errorf("Expected load 0 for idle worker, got %d", worker.GetLoad())
	}

	// Busy worker should have 100 load
	worker.Status = msgprotocol.AgentStatusBusy
	if worker.GetLoad() != 100 {
		t.Errorf("Expected load 100 for busy worker, got %d", worker.GetLoad())
	}
}

func TestWorker_SetOffline(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker.SetOffline()

	if worker.Status != msgprotocol.AgentStatusOffline {
		t.Errorf("Expected status 'offline', got '%s'", worker.Status)
	}
}

func TestWorker_SetOnline(t *testing.T) {
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker.SetOnline()

	if worker.Status != msgprotocol.AgentStatusIdle {
		t.Errorf("Expected status 'idle' after going online, got '%s'", worker.Status)
	}

	// Setting online should not change offline status
	worker.SetOffline()
	worker.SetOnline()
	if worker.Status != msgprotocol.AgentStatusOffline {
		t.Errorf("Expected status 'offline' to remain, got '%s'", worker.Status)
	}
}

// Pool tests

func TestNewPool(t *testing.T) {
	pool := NewPool(10)

	if pool == nil {
		t.Fatal("Expected pool to not be nil")
	}
	if pool.GetWorkerCount() != 0 {
		t.Errorf("Expected 0 workers, got %d", pool.GetWorkerCount())
	}
	if pool.GetCapacity() != 10 {
		t.Errorf("Expected capacity 10, got %d", pool.GetCapacity())
	}
}

func TestNewPool_Unlimited(t *testing.T) {
	pool := NewPool(0)

	if pool.GetAvailableCapacity() != -1 {
		t.Errorf("Expected unlimited capacity (-1), got %d", pool.GetAvailableCapacity())
	}
}

func TestPool_AddWorker(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	err := pool.AddWorker(worker)
	if err != nil {
		t.Errorf("Expected no error, got '%v'", err)
	}
	if pool.GetWorkerCount() != 1 {
		t.Errorf("Expected 1 worker, got %d", pool.GetWorkerCount())
	}
}

func TestPool_AddWorker_Nil(t *testing.T) {
	pool := NewPool(10)

	err := pool.AddWorker(nil)
	if err == nil {
		t.Error("Expected error when adding nil worker")
	}
}

func TestPool_AddWorker_Duplicate(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})

	pool.AddWorker(worker)
	err := pool.AddWorker(worker)
	if err == nil {
		t.Error("Expected error when adding duplicate worker")
	}
}

func TestPool_AddWorker_AtCapacity(t *testing.T) {
	pool := NewPool(2)
	worker1 := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker2 := NewWorker("w2", "Worker 2", "http://localhost:8082", "tenant1", []string{"browser"})
	worker3 := NewWorker("w3", "Worker 3", "http://localhost:8083", "tenant1", []string{"browser"})

	pool.AddWorker(worker1)
	pool.AddWorker(worker2)
	err := pool.AddWorker(worker3)
	if err == nil {
		t.Error("Expected error when pool is at capacity")
	}
}

func TestPool_RemoveWorker(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	pool.AddWorker(worker)

	err := pool.RemoveWorker("w1")
	if err != nil {
		t.Errorf("Expected no error, got '%v'", err)
	}
	if pool.GetWorkerCount() != 0 {
		t.Errorf("Expected 0 workers, got %d", pool.GetWorkerCount())
	}
}

func TestPool_RemoveWorker_NotFound(t *testing.T) {
	pool := NewPool(10)

	err := pool.RemoveWorker("nonexistent")
	if err == nil {
		t.Error("Expected error when removing nonexistent worker")
	}
}

func TestPool_GetWorker(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	pool.AddWorker(worker)

	result := pool.GetWorker("w1")
	if result == nil {
		t.Fatal("Expected worker to be found")
	}
	if result.ID != "w1" {
		t.Errorf("Expected worker ID 'w1', got '%s'", result.ID)
	}
}

func TestPool_GetWorker_NotFound(t *testing.T) {
	pool := NewPool(10)

	result := pool.GetWorker("nonexistent")
	if result != nil {
		t.Error("Expected nil for nonexistent worker")
	}
}

func TestPool_GetAvailableWorker(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	pool.AddWorker(worker)

	result := pool.GetAvailableWorker("browser")
	if result == nil {
		t.Fatal("Expected available worker to be found")
	}
	if result.ID != "w1" {
		t.Errorf("Expected worker ID 'w1', got '%s'", result.ID)
	}
}

func TestPool_GetAvailableWorker_NoMatch(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	pool.AddWorker(worker)

	result := pool.GetAvailableWorker("data")
	if result != nil {
		t.Error("Expected nil for non-matching capability")
	}
}

func TestPool_GetAvailableWorker_BusyWorker(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker.Status = msgprotocol.AgentStatusBusy
	pool.AddWorker(worker)

	result := pool.GetAvailableWorker("browser")
	if result != nil {
		t.Error("Expected nil when all workers are busy")
	}
}

func TestPool_GetAllWorkers(t *testing.T) {
	pool := NewPool(10)
	worker1 := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker2 := NewWorker("w2", "Worker 2", "http://localhost:8082", "tenant1", []string{"api"})
	pool.AddWorker(worker1)
	pool.AddWorker(worker2)

	workers := pool.GetAllWorkers()
	if len(workers) != 2 {
		t.Errorf("Expected 2 workers, got %d", len(workers))
	}
}

func TestPool_GetWorkerCount(t *testing.T) {
	pool := NewPool(10)
	if pool.GetWorkerCount() != 0 {
		t.Errorf("Expected 0 workers, got %d", pool.GetWorkerCount())
	}

	pool.AddWorker(NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"}))
	if pool.GetWorkerCount() != 1 {
		t.Errorf("Expected 1 worker, got %d", pool.GetWorkerCount())
	}
}

func TestPool_GetAvailableWorkerCount(t *testing.T) {
	pool := NewPool(10)
	pool.AddWorker(NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"}))

	w2 := NewWorker("w2", "Worker 2", "http://localhost:8082", "tenant1", []string{"api"})
	w2.Status = msgprotocol.AgentStatusBusy
	pool.AddWorker(w2)

	if pool.GetAvailableWorkerCount() != 1 {
		t.Errorf("Expected 1 available worker, got %d", pool.GetAvailableWorkerCount())
	}
}

func TestPool_GetWorkersByCapability(t *testing.T) {
	pool := NewPool(10)
	worker1 := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker2 := NewWorker("w2", "Worker 2", "http://localhost:8082", "tenant1", []string{"api"})
	worker3 := NewWorker("w3", "Worker 3", "http://localhost:8083", "tenant1", []string{"browser", "api"})
	pool.AddWorker(worker1)
	pool.AddWorker(worker2)
	pool.AddWorker(worker3)

	workers := pool.GetWorkersByCapability("browser")
	if len(workers) != 2 {
		t.Errorf("Expected 2 workers with 'browser' capability, got %d", len(workers))
	}
}

func TestPool_GetWorkersByStatus(t *testing.T) {
	pool := NewPool(10)
	worker1 := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker2 := NewWorker("w2", "Worker 2", "http://localhost:8082", "tenant1", []string{"api"})
	worker2.Status = msgprotocol.AgentStatusBusy
	pool.AddWorker(worker1)
	pool.AddWorker(worker2)

	idleWorkers := pool.GetWorkersByStatus(msgprotocol.AgentStatusIdle)
	if len(idleWorkers) != 1 {
		t.Errorf("Expected 1 idle worker, got %d", len(idleWorkers))
	}

	busyWorkers := pool.GetWorkersByStatus(msgprotocol.AgentStatusBusy)
	if len(busyWorkers) != 1 {
		t.Errorf("Expected 1 busy worker, got %d", len(busyWorkers))
	}
}

func TestPool_SetAllOffline(t *testing.T) {
	pool := NewPool(10)
	pool.AddWorker(NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"}))
	pool.AddWorker(NewWorker("w2", "Worker 2", "http://localhost:8082", "tenant1", []string{"api"}))

	pool.SetAllOffline()

	workers := pool.GetAllWorkers()
	for _, w := range workers {
		if w.Status != msgprotocol.AgentStatusOffline {
			t.Errorf("Expected worker %s to be offline, got '%s'", w.ID, w.Status)
		}
	}
}

func TestPool_Clear(t *testing.T) {
	pool := NewPool(10)
	pool.AddWorker(NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"}))
	pool.AddWorker(NewWorker("w2", "Worker 2", "http://localhost:8082", "tenant1", []string{"api"}))

	pool.Clear()

	if pool.GetWorkerCount() != 0 {
		t.Errorf("Expected 0 workers after clear, got %d", pool.GetWorkerCount())
	}
}

func TestPool_GetCapacity(t *testing.T) {
	pool := NewPool(10)
	if pool.GetCapacity() != 10 {
		t.Errorf("Expected capacity 10, got %d", pool.GetCapacity())
	}
}

func TestPool_GetAvailableCapacity(t *testing.T) {
	pool := NewPool(5)
	if pool.GetAvailableCapacity() != 5 {
		t.Errorf("Expected available capacity 5, got %d", pool.GetAvailableCapacity())
	}

	pool.AddWorker(NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"}))
	if pool.GetAvailableCapacity() != 4 {
		t.Errorf("Expected available capacity 4, got %d", pool.GetAvailableCapacity())
	}
}

func TestPool_AssignTask(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	pool.AddWorker(worker)

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
		Title:  "Test Task",
	}

	resultWorker, result := pool.AssignTask(task, "browser")

	if resultWorker == nil {
		t.Fatal("Expected worker to be assigned")
	}
	if result == nil {
		t.Fatal("Expected result to not be nil")
	}
	if result.TaskID != "task-1" {
		t.Errorf("Expected task ID 'task-1', got '%s'", result.TaskID)
	}
}

func TestPool_AssignTask_NoAvailableWorker(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	worker.Status = msgprotocol.AgentStatusBusy
	pool.AddWorker(worker)

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
		Title:  "Test Task",
	}

	resultWorker, result := pool.AssignTask(task, "browser")

	if resultWorker != nil {
		t.Error("Expected nil worker when no available workers")
	}
	if result != nil {
		t.Error("Expected nil result when no available workers")
	}
}

func TestPool_AssignTask_NoCapability(t *testing.T) {
	pool := NewPool(10)
	worker := NewWorker("w1", "Worker 1", "http://localhost:8081", "tenant1", []string{"browser"})
	pool.AddWorker(worker)

	task := msgprotocol.TaskPayload{
		TaskID: "task-1",
		Title:  "Test Task",
	}

	resultWorker, result := pool.AssignTask(task, "data")

	if resultWorker != nil {
		t.Error("Expected nil worker when no worker has required capability")
	}
	if result != nil {
		t.Error("Expected nil result when no worker has required capability")
	}
}
