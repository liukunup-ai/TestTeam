// Package worker provides the Worker Pool implementation for managing multiple workers.
package worker

import (
	"fmt"
	"sync"

	"github.com/test-agent/backend/internal/agent/msgprotocol"
)

// Pool manages a collection of Worker agents.
type Pool struct {
	mu       sync.RWMutex
	workers  map[string]*Worker
	capacity int // Maximum number of workers
}

// NewPool creates a new Worker Pool with the given capacity.
// If capacity is 0, the pool has unlimited capacity.
func NewPool(capacity int) *Pool {
	return &Pool{
		workers:  make(map[string]*Worker),
		capacity: capacity,
	}
}

// AddWorker adds a worker to the pool.
// Returns an error if the pool is at capacity or worker is nil.
func (p *Pool) AddWorker(worker *Worker) error {
	if worker == nil {
		return fmt.Errorf("worker cannot be nil")
	}

	p.mu.Lock()
	defer p.mu.Unlock()

	// Check capacity
	if p.capacity > 0 && len(p.workers) >= p.capacity {
		return fmt.Errorf("pool is at capacity (%d/%d)", len(p.workers), p.capacity)
	}

	// Check for duplicate ID
	if _, exists := p.workers[worker.ID]; exists {
		return fmt.Errorf("worker with ID %s already exists", worker.ID)
	}

	p.workers[worker.ID] = worker
	return nil
}

// RemoveWorker removes a worker from the pool by ID.
// Returns an error if the worker is not found.
func (p *Pool) RemoveWorker(workerID string) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.workers[workerID]; !exists {
		return fmt.Errorf("worker with ID %s not found", workerID)
	}

	delete(p.workers, workerID)
	return nil
}

// GetWorker retrieves a worker by ID.
// Returns nil if the worker is not found.
func (p *Pool) GetWorker(workerID string) *Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.workers[workerID]
}

// GetAvailableWorker returns an idle worker that has the specified capability.
// Returns nil if no suitable worker is found.
func (p *Pool) GetAvailableWorker(capability string) *Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Find an idle worker with the required capability
	for _, worker := range p.workers {
		if worker.Status == msgprotocol.AgentStatusIdle && worker.HasCapability(capability) {
			return worker
		}
	}

	return nil
}

// GetAllWorkers returns all workers in the pool.
func (p *Pool) GetAllWorkers() []*Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make([]*Worker, 0, len(p.workers))
	for _, worker := range p.workers {
		result = append(result, worker)
	}

	return result
}

// GetWorkerCount returns the number of workers in the pool.
func (p *Pool) GetWorkerCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return len(p.workers)
}

// GetAvailableWorkerCount returns the number of idle workers.
func (p *Pool) GetAvailableWorkerCount() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	count := 0
	for _, worker := range p.workers {
		if worker.Status == msgprotocol.AgentStatusIdle {
			count++
		}
	}

	return count
}

// GetWorkersByCapability returns all workers that have the specified capability.
func (p *Pool) GetWorkersByCapability(capability string) []*Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make([]*Worker, 0)
	for _, worker := range p.workers {
		if worker.HasCapability(capability) {
			result = append(result, worker)
		}
	}

	return result
}

// GetWorkersByStatus returns all workers with the specified status.
func (p *Pool) GetWorkersByStatus(status msgprotocol.AgentStatus) []*Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	result := make([]*Worker, 0)
	for _, worker := range p.workers {
		if worker.Status == status {
			result = append(result, worker)
		}
	}

	return result
}

// SetAllOffline sets all workers to offline status.
// Useful for cleanup or shutdown scenarios.
func (p *Pool) SetAllOffline() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, worker := range p.workers {
		worker.SetOffline()
	}
}

// Clear removes all workers from the pool.
func (p *Pool) Clear() {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.workers = make(map[string]*Worker)
}

// GetCapacity returns the maximum capacity of the pool.
func (p *Pool) GetCapacity() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	return p.capacity
}

// GetAvailableCapacity returns the number of additional workers that can be added.
func (p *Pool) GetAvailableCapacity() int {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if p.capacity == 0 {
		return -1 // Unlimited
	}

	return p.capacity - len(p.workers)
}

// AssignTask assigns a task to an available worker with the specified capability.
// Returns the worker and result, or nil if no worker is available.
func (p *Pool) AssignTask(task msgprotocol.TaskPayload, capability string) (*Worker, *msgprotocol.ResultPayload) {
	worker := p.GetAvailableWorker(capability)
	if worker == nil {
		return nil, nil
	}

	// Execute the task
	result := worker.ExecuteTask(task)

	return worker, result
}
